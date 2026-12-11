package routerworkbench

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/encoding/protowire"
)

type GeoDomain struct{ Kind, Value string }
type GeoRange struct {
	Networks []netip.Prefix
	Inverse  bool
}
type GeoIndex struct {
	GeoSite map[string][]GeoDomain
	GeoIP   map[string]GeoRange
}

var domainKinds = [...]string{"DOMAIN-KEYWORD", "DOMAIN-REGEX", "DOMAIN-SUFFIX", "DOMAIN"}
var geoFiles = []string{"geosite.dat", "geoip.dat", "Country.mmdb"}
var geoFilesMu sync.RWMutex

// V2Ray GeoSiteList and GeoIPList use repeated message field 1. Entries
// share the tag and repeated item fields, and GeoIP adds a reverse-match bit.
type geoField struct {
	number protowire.Number
	bytes  []byte
	value  uint64
}

func geoFields(data []byte, consume func(geoField) error) error {
	for len(data) > 0 {
		number, wire, n := protowire.ConsumeTag(data)
		if n < 0 {
			return protowire.ParseError(n)
		}
		data = data[n:]
		field := geoField{number: number}
		switch wire {
		case protowire.BytesType:
			field.bytes, n = protowire.ConsumeBytes(data)
		case protowire.VarintType:
			field.value, n = protowire.ConsumeVarint(data)
		default:
			n = protowire.ConsumeFieldValue(number, wire, data)
		}
		if n < 0 {
			return protowire.ParseError(n)
		}
		if err := consume(field); err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}

func (index *GeoIndex) parse(kind string, data []byte) error {
	if kind == "geosite" {
		index.GeoSite = map[string][]GeoDomain{}
	} else {
		index.GeoIP = map[string]GeoRange{}
	}
	return geoFields(data, func(entry geoField) error {
		if entry.number != 1 || entry.bytes == nil {
			return nil
		}
		var tag string
		var reverse bool
		domains, prefixes := []GeoDomain{}, []netip.Prefix{}
		err := geoFields(entry.bytes, func(field geoField) error {
			switch field.number {
			case 1:
				tag = strings.ToLower(string(field.bytes))
			case 2:
				var number uint64
				var value []byte
				if err := geoFields(field.bytes, func(part geoField) error {
					if kind == "geosite" {
						if part.number == 1 {
							number = part.value
						} else if part.number == 2 {
							value = part.bytes
						}
					} else if part.number == 1 {
						value = part.bytes
					} else if part.number == 2 {
						number = part.value
					}
					return nil
				}); err != nil {
					return err
				}
				if kind == "geosite" {
					if number < uint64(len(domainKinds)) {
						domains = append(domains, GeoDomain{domainKinds[number], string(value)})
					}
				} else {
					ip, ok := netip.AddrFromSlice(value)
					if !ok || number > uint64(ip.BitLen()) {
						return fmt.Errorf("无效 GeoIP CIDR")
					}
					prefixes = append(prefixes, netip.PrefixFrom(ip, int(number)).Masked())
				}
			case 3:
				reverse = field.value != 0
			}
			return nil
		})
		if err != nil {
			return err
		}
		if kind == "geosite" {
			index.GeoSite[tag] = domains
		} else {
			index.GeoIP[tag] = GeoRange{prefixes, reverse}
		}
		return nil
	})
}

func cacheRoot() string {
	if dir := os.Getenv("TP_GEO_CACHE_DIR"); dir != "" {
		return dir
	}
	if info, err := os.Stat("/tpdata/trojan-panel"); err == nil && info.IsDir() {
		return "/tpdata/trojan-panel/geo-cache"
	}
	return filepath.Join(".cache", "geo")
}

func ReadGeoFile(id, filename string) ([]byte, error) {
	if !ValidID(id) || !contains(geoFiles, filename) {
		return nil, os.ErrNotExist
	}
	geoFilesMu.RLock()
	defer geoFilesMu.RUnlock()
	return os.ReadFile(filepath.Join(cacheRoot(), id, filename))
}

func (index *GeoIndex) load(root, id, kind string) error {
	data, err := os.ReadFile(filepath.Join(root, id, kind+".dat"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return index.parse(kind, data)
}

func LoadGeoIndex(id string) (GeoIndex, error) {
	var index GeoIndex
	if !ValidID(id) {
		return index, os.ErrNotExist
	}
	geoFilesMu.RLock()
	defer geoFilesMu.RUnlock()
	root := cacheRoot()
	if err := index.load(root, id, "geosite"); err != nil {
		return index, err
	}
	return index, index.load(root, id, "geoip")
}

func sortedTags[T any](data map[string]T) []string {
	tags := make([]string, 0, len(data))
	for tag := range data {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	return tags
}

func downloadGeo(ctx context.Context, client *http.Client, location, filename string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, resp.Body)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func SyncGeo(ctx context.Context, source GeoSource, persist func(GeoSource) error) (GeoSource, error) {
	root := cacheRoot()
	if !ValidID(source.ID) {
		return source, fmt.Errorf("Geo 源 ID 无效")
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return source, err
	}
	staging, err := os.MkdirTemp(root, ".geo-sync-")
	if err != nil {
		return source, err
	}
	defer os.RemoveAll(staging)
	ctx, cancel := context.WithTimeout(ctx, 55*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 30 * time.Second}
	for i, location := range []*string{source.GeoSiteURL, source.GeoIPURL, source.MMDBURL} {
		if Value(location) != "" {
			if err := downloadGeo(ctx, client, *location, filepath.Join(staging, geoFiles[i])); err != nil {
				return source, fmt.Errorf("下载 %s 失败：%w", geoFiles[i], err)
			}
		}
	}
	var index GeoIndex
	for _, kind := range []string{"geosite", "geoip"} {
		if err := index.load(root, filepath.Base(staging), kind); err != nil {
			return source, fmt.Errorf("解析 %s.dat 失败：%w", kind, err)
		}
	}
	source.LastSyncedAt = Ptr(time.Now().UTC())
	source.AvailableGeoSiteTags = sortedTags(index.GeoSite)
	source.AvailableGeoIPTags = sortedTags(index.GeoIP)

	geoFilesMu.Lock()
	defer geoFilesMu.Unlock()
	directory := filepath.Join(root, source.ID)
	backup := staging + "-previous"
	if err := os.Rename(directory, backup); err != nil && !errors.Is(err, os.ErrNotExist) {
		return source, err
	}
	if err := os.Rename(staging, directory); err != nil {
		_ = os.Rename(backup, directory)
		return source, err
	}
	if err := persist(source); err != nil {
		if restoreErr := os.Rename(directory, staging); restoreErr != nil {
			return source, fmt.Errorf("保存 Geo 同步结果失败：%v，恢复缓存失败：%w", err, restoreErr)
		}
		if restoreErr := os.Rename(backup, directory); restoreErr != nil && !errors.Is(restoreErr, os.ErrNotExist) {
			return source, fmt.Errorf("保存 Geo 同步结果失败：%v，恢复缓存失败：%w", err, restoreErr)
		}
		return source, err
	}
	_ = os.RemoveAll(backup)
	return source, nil
}

func DeleteGeoCache(id string, remove func() error) error {
	if !ValidID(id) {
		return os.ErrNotExist
	}
	geoFilesMu.Lock()
	defer geoFilesMu.Unlock()
	root := cacheRoot()
	directory := filepath.Join(root, id)
	if _, err := os.Stat(directory); errors.Is(err, os.ErrNotExist) {
		return remove()
	} else if err != nil {
		return err
	}
	staging, err := os.MkdirTemp(root, ".geo-delete-")
	if err != nil {
		return err
	}
	backup := filepath.Join(staging, id)
	if err := os.Rename(directory, backup); err != nil {
		_ = os.Remove(staging)
		return err
	}
	if err := remove(); err != nil {
		if restoreErr := os.Rename(backup, directory); restoreErr != nil {
			return fmt.Errorf("删除 Geo 源失败：%v，恢复缓存失败：%w", err, restoreErr)
		}
		_ = os.Remove(staging)
		return err
	}
	return os.RemoveAll(staging)
}

func GeoSlice(id, kind, tag string) ([]byte, error) {
	if !ValidID(id) || (kind != "geosite" && kind != "geoip") {
		return nil, os.ErrNotExist
	}
	tag = strings.ToLower(strings.TrimSuffix(tag, ".list"))
	root := cacheRoot()
	cache := filepath.Join(root, id, "slices", fmt.Sprintf("%x.list", sha256.Sum256([]byte(kind+"/"+tag))))
	geoFilesMu.RLock()
	cached, err := os.ReadFile(cache)
	geoFilesMu.RUnlock()
	if !errors.Is(err, os.ErrNotExist) {
		return cached, err
	}
	geoFilesMu.Lock()
	defer geoFilesMu.Unlock()
	if cached, err = os.ReadFile(cache); !errors.Is(err, os.ErrNotExist) {
		return cached, err
	}
	var index GeoIndex
	if err := index.load(root, id, kind); err != nil {
		return nil, err
	}
	var body strings.Builder
	if kind == "geosite" {
		domains, ok := index.GeoSite[tag]
		if !ok {
			return nil, os.ErrNotExist
		}
		for _, domain := range domains {
			fmt.Fprintf(&body, "%s,%s\n", domain.Kind, domain.Value)
		}
	} else {
		entry, ok := index.GeoIP[tag]
		if !ok || entry.Inverse {
			return nil, os.ErrNotExist
		}
		for _, prefix := range entry.Networks {
			kind := "IP-CIDR"
			if prefix.Addr().Is6() {
				kind = "IP-CIDR6"
			}
			fmt.Fprintf(&body, "%s,%s\n", kind, prefix)
		}
	}
	if err := os.MkdirAll(filepath.Dir(cache), 0755); err != nil {
		return nil, err
	}
	data := []byte(body.String())
	if err := os.WriteFile(cache, data, 0644); err != nil {
		return nil, err
	}
	return data, nil
}
