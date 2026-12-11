package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"trojan-panel/dao"
	"trojan-panel/model"
	"trojan-panel/model/bo"
	"trojan-panel/model/constant"
	workbench "trojan-panel/service/routerworkbench"
	"trojan-panel/util"

	"github.com/sirupsen/logrus"
)

func RouterAdminPool() ([]workbench.Node, error) {
	panel, err := dao.RouterPanelNodes()
	if err != nil {
		return nil, err
	}
	return routerNodePool(panel, nil)
}

func routerNodePool(panel []model.Node, account *model.Account) ([]workbench.Node, error) {
	meta, err := dao.RouterNodeMeta()
	if err != nil {
		return nil, err
	}
	names, err := dao.RouterServerNames()
	if err != nil {
		return nil, err
	}
	custom, err := dao.RouterCustomNodes()
	if err != nil {
		return nil, err
	}
	pool := make([]workbench.Node, 0, len(panel)+len(custom))
	for _, item := range panel {
		node, err := routerPanelNode(item, account)
		if err != nil {
			return nil, fmt.Errorf("加载节点 %s 失败：%w", dao.PanelRouterID(*item.Id), err)
		}
		if node.Protocol == "" {
			continue
		}
		node.ServerName = names[*item.NodeServerId]
		if scope, ok := meta[node.ID]; ok {
			node.Platforms, node.IsLocalOnly, node.Enabled = scope.Platforms, scope.IsLocalOnly, scope.Enabled
		}
		pool = append(pool, node)
	}
	return append(pool, custom...), nil
}

func routerPanelNode(item model.Node, account *model.Account) (workbench.Node, error) {
	p := map[string]any{}
	node := workbench.Node{ID: dao.PanelRouterID(*item.Id), Name: *item.Name, Source: "panel", PanelNodeID: item.Id,
		Server: strings.Trim(*item.Domain, "[]"), Port: int(item.ClientPort()), Params: p, Platforms: []string{"all"}, Enabled: true}
	password, username := "preview-password", "preview-user"
	if account != nil {
		password, username = *account.Pass, *account.Username
	}
	switch *item.NodeTypeId {
	case constant.Xray:
		detail, err := dao.SelectNodeXrayById(item.NodeSubId)
		if err != nil {
			return node, err
		}
		node.Protocol = *detail.Protocol
		switch node.Protocol {
		case constant.ProtocolVless, constant.ProtocolVmess:
			uuid := "00000000-0000-4000-8000-000000000000"
			if account != nil {
				uuid = util.GenerateUUID(password)
			}
			p["uuid"], p["udp"] = uuid, true
			if node.Protocol == constant.ProtocolVless {
				p["flow"], p["encryption"] = stringValue(detail.XrayFlow), "none"
			} else {
				p["alterId"], p["cipher"] = 0, "auto"
			}
			if uintValue(detail.XudpEnable) == 1 {
				p["packet-encoding"], p["packetEncoding"] = "xudp", "xudp"
			}
		case constant.ProtocolTrojan:
			p["password"], p["udp"] = password, true
		case constant.ProtocolShadowsocks:
			node.Protocol = "ss"
			p["method"], p["password"], p["udp"] = stringValue(detail.XraySSMethod), password, true
			if uintValue(detail.UotEnable) == 1 {
				p["udp-over-tcp"], p["udp-over-tcp-version"] = true, routerUOTVersion(detail.UotVersion)
			}
		case constant.ProtocolSocks:
			node.Protocol = "socks5"
			if account != nil {
				username, password = util.SocksCredentials(*account.Id, password)
			}
			p["username"], p["password"] = username, password
		default:
			node.Protocol = ""
			return node, nil
		}
		if uintValue(detail.MuxEnable) == 1 && (node.Protocol == "vless" || node.Protocol == "vmess" || node.Protocol == "trojan") {
			p["smux"] = map[string]any{"enabled": true, "protocol": "h2mux"}
		}
		if err := routerXrayParams(&node, detail); err != nil {
			return node, err
		}
	case constant.Hysteria2:
		detail, err := dao.SelectNodeHysteria2ById(item.NodeSubId)
		if err != nil {
			return node, err
		}
		node.Protocol = "hysteria2"
		p["password"], p["security"], p["sni"] = password, "tls", stringValue(detail.ServerName)
		p["allowInsecure"] = uintValue(detail.Insecure) == 1
		p["up"], p["down"] = workbench.Value(detail.UpMbps), workbench.Value(detail.DownMbps)
		if obfs := stringValue(detail.ObfsPassword); obfs != "" {
			if account == nil {
				obfs = "preview-obfs-password"
			}
			p["obfs"], p["obfs-password"] = "salamander", obfs
		}
		if ports := normalizedHysteria2PortHopping(detail.PortHopping); ports != "" {
			p["ports"] = ports
			interval := uintValue(detail.HopInterval)
			if interval == 0 {
				interval = 30
			}
			p["hop-interval"] = interval
		}
	case constant.TrojanGo:
		detail, err := dao.SelectNodeTrojanGoById(item.NodeSubId)
		if err != nil {
			return node, err
		}
		node.Protocol = "trojan"
		p["password"], p["security"], p["sni"], p["udp"] = password, "tls", stringValue(detail.Sni), true
		if uintValue(detail.WebsocketEnable) == 1 {
			p["type"], p["path"], p["host"] = "ws", stringValue(detail.WebsocketPath), stringValue(detail.WebsocketHost)
		}
		if uintValue(detail.SsEnable) == 1 {
			ssPass := stringValue(detail.SsPassword)
			if account == nil {
				ssPass = "preview-ss-password"
			}
			p["encryption"] = "ss;" + stringValue(detail.SsMethod) + ":" + ssPass
		}
	case constant.NaiveProxy:
		node.Protocol = "http"
		p["username"], p["password"], p["security"], p["sni"] = username, password, "tls", node.Server
	}
	if sni, ok := p["sni"]; ok && sni == "" {
		p["sni"] = node.Server
	}
	return node, nil
}

func routerXrayParams(node *workbench.Node, detail *model.NodeXray) error {
	p := node.Params
	var stream struct {
		bo.StreamSettings
		GRPC struct {
			ServiceName string `json:"serviceName"`
		} `json:"grpcSettings"`
	}
	if raw := stringValue(detail.StreamSettings); raw != "" {
		if err := json.Unmarshal([]byte(raw), &stream); err != nil {
			return errors.New("节点传输参数格式无效")
		}
	}
	if value := stream.Network; value != "" {
		p["type"] = value
	}
	if value := stream.Security; value != "" {
		p["security"] = value
	}
	switch stream.Security {
	case "tls":
		p["sni"], p["fp"], p["allowInsecure"] = stream.TlsSettings.ServerName, stream.TlsSettings.Fingerprint, stream.TlsSettings.AllowInsecure
		if len(stream.TlsSettings.Alpn) > 0 {
			p["alpn"] = stream.TlsSettings.Alpn
		}
	case "reality":
		reality := stream.RealitySettings
		p["pbk"], p["fp"], p["spx"] = stringValue(detail.RealityPbk), reality.Fingerprint, reality.SpiderX
		if len(reality.ServerNames) > 0 {
			p["sni"] = reality.ServerNames[0]
		}
		if len(reality.ShortIds) > 0 {
			p["sid"] = reality.ShortIds[0]
		}
	}
	switch stream.Network {
	case "ws":
		p["path"], p["host"] = stream.WsSettings.Path, stream.WsSettings.Headers.Host
	case "grpc":
		p["serviceName"] = stream.GRPC.ServiceName
	}
	if raw := stringValue(detail.Settings); raw != "" && (node.Protocol == "vmess" || node.Protocol == "socks5") {
		var settings struct {
			Encryption string `json:"encryption"`
			UDP        bool   `json:"udp"`
		}
		if err := json.Unmarshal([]byte(raw), &settings); err != nil {
			return errors.New("节点协议参数格式无效")
		}
		if node.Protocol == "vmess" && settings.Encryption == "none" {
			p["cipher"] = "none"
		}
		if node.Protocol == "socks5" {
			p["udp"] = settings.UDP
		}
	}
	return nil
}

func routerUOTVersion(version *uint) uint {
	if value := uintValue(version); value == 1 || value == 2 {
		return value
	}
	return 2
}

func RouterGeoForProfile(profile workbench.Profile) (*workbench.GeoSource, error) {
	if profile.GeoSourceID == nil {
		return nil, nil
	}
	source, err := dao.RouterGeoSource(*profile.GeoSourceID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &source, err
}

var routerGeoWrites sync.Mutex

func SaveRouterGeo(source workbench.GeoSource) (workbench.GeoSource, error) {
	routerGeoWrites.Lock()
	defer routerGeoWrites.Unlock()
	old, err := dao.RouterGeoSource(source.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return source, err
	}
	source.LastSyncedAt = old.LastSyncedAt
	source.AvailableGeoSiteTags = workbench.Array(old.AvailableGeoSiteTags)
	source.AvailableGeoIPTags = workbench.Array(old.AvailableGeoIPTags)
	return source, dao.SaveRouterGeoSource(source)
}

func DeleteRouterGeo(id string) error {
	routerGeoWrites.Lock()
	defer routerGeoWrites.Unlock()
	return workbench.DeleteGeoCache(id, func() error { return dao.DeleteRouterGeoSource(id) })
}

func SyncRouterGeo(ctx context.Context, id string) (workbench.GeoSource, error) {
	return syncRouterGeo(ctx, id, false)
}

func syncRouterGeo(ctx context.Context, id string, scheduled bool) (workbench.GeoSource, error) {
	routerGeoWrites.Lock()
	defer routerGeoWrites.Unlock()
	source, err := dao.RouterGeoSource(id)
	if err != nil {
		return source, err
	}
	if scheduled && !geoSyncDue(source) {
		return source, nil
	}
	return workbench.SyncGeo(ctx, source, dao.SaveRouterGeoSource)
}

func SyncDueRouterGeo() {
	sources, err := dao.RouterGeoSources()
	if err != nil {
		logrus.Warnf("查询 Geo 同步计划失败：%v", err)
		return
	}
	for _, source := range sources {
		if !geoSyncDue(source) {
			continue
		}
		if _, err := syncRouterGeo(context.Background(), source.ID, true); err != nil {
			logrus.Warnf("同步 Geo 源 %s 失败：%v", source.ID, err)
		}
	}
}

func geoSyncDue(source workbench.GeoSource) bool {
	hasURL := workbench.Value(source.GeoSiteURL) != "" || workbench.Value(source.GeoIPURL) != "" || workbench.Value(source.MMDBURL) != ""
	return hasURL && (source.LastSyncedAt == nil || time.Since(*source.LastSyncedAt).Hours() >= float64(source.AutoSyncHours))
}
