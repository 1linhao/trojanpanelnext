package routerworkbench

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const ProbeURL = "https://www.gstatic.com/generate_204"

type Node struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Source      string         `json:"source"`
	PanelNodeID *uint          `json:"panel_node_id,omitempty"`
	ServerName  string         `json:"server_name,omitempty"`
	Protocol    string         `json:"protocol"`
	Server      string         `json:"server"`
	Port        int            `json:"port"`
	Params      map[string]any `json:"params"`
	IsLocalOnly bool           `json:"is_local_only"`
	Platforms   []string       `json:"platforms"`
	Enabled     bool           `json:"enabled"`
}

func (n *Node) UnmarshalJSON(data []byte) error {
	type node Node
	v := node{Source: "custom", Enabled: true, Platforms: []string{"all"}, Params: map[string]any{}}
	err := json.Unmarshal(data, &v)
	*n = Node(v)
	return err
}

type Profile struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	IsActive         bool      `json:"is_active"`
	UseAllPanelNodes bool      `json:"use_all_panel_nodes"`
	GeoSourceID      *string   `json:"geo_source_id"`
	NodeIDs          []string  `json:"node_ids"`
	RoutingFallback  string    `json:"routing_fallback"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type ProxyGroup struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Strategy    string          `json:"strategy"`
	MatcherType string          `json:"matcher_type"`
	Members     json.RawMessage `json:"members"`
	TestURL     *string         `json:"test_url"`
	IntervalSec int             `json:"interval_sec"`
	SortOrder   int             `json:"sort_order"`
}

func (g *ProxyGroup) UnmarshalJSON(data []byte) error {
	type group ProxyGroup
	v := group{Strategy: "select", MatcherType: "explicit", Members: json.RawMessage("[]"), IntervalSec: 300}
	err := json.Unmarshal(data, &v)
	*g = ProxyGroup(v)
	return err
}

func (g ProxyGroup) ExplicitMembers() ([]string, error) {
	ids := []string{}
	err := json.Unmarshal(g.Members, &ids)
	return ids, err
}

type Condition struct {
	Type   string `json:"type"`
	Value  string `json:"value"`
	Negate bool   `json:"negate"`
}

type Rule struct {
	ID         string      `json:"id"`
	Enabled    bool        `json:"enabled"`
	Note       string      `json:"note"`
	Conditions []Condition `json:"conditions"`
	Action     string      `json:"action"`
	Clients    []string    `json:"clients"`
}

func (r *Rule) UnmarshalJSON(data []byte) error {
	type rule Rule
	v := rule{Enabled: true, Clients: []string{"all"}}
	err := json.Unmarshal(data, &v)
	*r = Rule(v)
	return err
}

type RuleGroup struct {
	ID       string `json:"id"`
	Priority int    `json:"priority"`
	Name     string `json:"name"`
	Enabled  bool   `json:"enabled"`
	Rules    []Rule `json:"rules"`
}

func (g *RuleGroup) UnmarshalJSON(data []byte) error {
	type group RuleGroup
	v := group{Enabled: true, Rules: []Rule{}}
	err := json.Unmarshal(data, &v)
	*g = RuleGroup(v)
	return err
}

type DNSRule struct {
	ID         string      `json:"id"`
	Enabled    bool        `json:"enabled"`
	Conditions []Condition `json:"conditions"`
	Action     string      `json:"action"`
}

func (r *DNSRule) UnmarshalJSON(data []byte) error {
	type rule DNSRule
	v := rule{Enabled: true}
	err := json.Unmarshal(data, &v)
	*r = DNSRule(v)
	return err
}

type DNSRuleGroup struct {
	ID       string    `json:"id"`
	Priority int       `json:"priority"`
	Name     string    `json:"name"`
	Enabled  bool      `json:"enabled"`
	Rules    []DNSRule `json:"rules"`
}

func (g *DNSRuleGroup) UnmarshalJSON(data []byte) error {
	type group DNSRuleGroup
	v := group{Enabled: true, Rules: []DNSRule{}}
	err := json.Unmarshal(data, &v)
	*g = DNSRuleGroup(v)
	return err
}

type DNSUpstream struct {
	ID      string `json:"id"`
	Address string `json:"address"`
}

type DNSConfig struct {
	Upstreams        []DNSUpstream  `json:"upstreams"`
	Rules            []DNSRuleGroup `json:"rules"`
	FallbackUpstream *string        `json:"fallback_upstream"`
	DisableIPv6      bool           `json:"disable_ipv6"`
}

type GeoSource struct {
	ID                   string     `json:"id"`
	Name                 string     `json:"name"`
	GeoSiteURL           *string    `json:"geosite_dat_url"`
	GeoIPURL             *string    `json:"geoip_dat_url"`
	MMDBURL              *string    `json:"geoip_mmdb_url"`
	ShadowrocketTemplate *string    `json:"sr_ruleset_url_template"`
	AutoSyncHours        int        `json:"auto_sync_hours"`
	LastSyncedAt         *time.Time `json:"last_synced_at"`
	AvailableGeoSiteTags []string   `json:"available_geosite_tags"`
	AvailableGeoIPTags   []string   `json:"available_geoip_tags"`
}

type TemplateOverride struct {
	ClientType      string `json:"client_type"`
	TemplateContent string `json:"template_content"`
	Enabled         bool   `json:"enabled"`
}

type Draft struct {
	Profile          Profile            `json:"profile"`
	Nodes            []Node             `json:"nodes"`
	Groups           []ProxyGroup       `json:"groups"`
	Routing          []RuleGroup        `json:"routing"`
	DNS              DNSConfig          `json:"dns"`
	Templates        []TemplateOverride `json:"templates"`
	DefaultTemplates map[string]string  `json:"default_templates"`
}

func Array[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func (d *Draft) Normalize() {
	d.Nodes = Array(d.Nodes)
	d.Profile.NodeIDs = Array(d.Profile.NodeIDs)
	if d.Profile.RoutingFallback == "" {
		d.Profile.RoutingFallback = "direct"
	}
	d.Groups = Array(d.Groups)
	d.Routing = Array(d.Routing)
	d.DNS.Upstreams = Array(d.DNS.Upstreams)
	d.DNS.Rules = Array(d.DNS.Rules)
	d.Templates = Array(d.Templates)
	d.DefaultTemplates = DefaultTemplates()
}

type Location struct {
	Tab      string  `json:"tab"`
	EntityID *string `json:"entity_id"`
	GroupID  *string `json:"group_id"`
	RuleID   *string `json:"rule_id"`
}

type Diagnostic struct {
	Message  string    `json:"message"`
	Location *Location `json:"location"`
}

type Warning struct {
	Code     string    `json:"code"`
	Message  string    `json:"message"`
	RuleID   *string   `json:"rule_id"`
	Location *Location `json:"location"`
}

type Preview struct {
	Content               string       `json:"content"`
	MediaType             string       `json:"media_type"`
	Valid                 bool         `json:"valid"`
	ValidationErrors      []string     `json:"validation_errors"`
	ValidationDiagnostics []Diagnostic `json:"validation_diagnostics"`
	Warnings              []Warning    `json:"warnings"`
}

type Flow struct {
	Domain      string `json:"domain"`
	Destination string `json:"dst_ip"`
	IPVersion   int    `json:"ip_version"`
	Protocol    string `json:"protocol"`
	Port        int    `json:"port"`
	ProcessName string `json:"process_name"`
	DNSQType    string `json:"dns_qtype"`
}

type RuleMatch struct {
	Action  string  `json:"action"`
	GroupID *string `json:"group_id"`
	RuleID  *string `json:"rule_id"`
}

type Simulation struct {
	Routing RuleMatch  `json:"routing"`
	DNS     *RuleMatch `json:"dns"`
}

func Ptr[T any](v T) *T { return &v }

func Value[T any](v *T) (zero T) {
	if v != nil {
		return *v
	}
	return zero
}

var idPattern = regexp.MustCompile(`^[a-zA-Z0-9_-][a-zA-Z0-9_.-]{0,127}$`)

func ValidID(id string) bool { return idPattern.MatchString(id) }

func contains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

func ValidPlatform(platform string) bool {
	return contains([]string{"linux", "windows", "android", "ios"}, platform)
}

func ValidProtocol(protocol string) bool {
	return contains([]string{"trojan", "vless", "vmess", "hysteria2", "ss", "socks5", "http", "wireguard"}, protocol)
}

func ValidClient(client string) bool {
	return contains([]string{"clash", "xray", "dae", "shadowrocket"}, client)
}

func ValidAction(action string) bool {
	kind, id, ref := strings.Cut(action, ":")
	if ref {
		return (kind == "group" || kind == "node") && ValidID(id)
	}
	return contains([]string{"direct", "must_direct", "block"}, action)
}

func ValidateNode(node Node) error {
	if !ValidID(node.ID) {
		return fmt.Errorf("节点 ID 无效")
	}
	for _, platform := range node.Platforms {
		if platform != "all" && !ValidPlatform(platform) {
			return fmt.Errorf("节点平台无效：%s", platform)
		}
	}
	if node.Source == "panel" || strings.HasPrefix(node.ID, "tp-") {
		return nil
	}
	if node.Source != "custom" || !ValidProtocol(node.Protocol) || node.Server == "" || node.Port < 1 || node.Port > 65535 {
		return fmt.Errorf("自定义节点协议、地址或端口无效")
	}
	return nil
}

func ValidateDraft(d Draft) error {
	p := d.Profile
	if !ValidID(p.ID) || !ValidAction(p.RoutingFallback) || (p.GeoSourceID != nil && !ValidID(*p.GeoSourceID)) {
		return fmt.Errorf("方案 ID、默认动作或 Geo 源 ID 无效")
	}
	for _, id := range p.NodeIDs {
		if !ValidID(id) {
			return fmt.Errorf("节点 ID 无效：%s", id)
		}
	}
	for _, group := range d.Groups {
		if !ValidID(group.ID) || group.IntervalSec <= 0 || !contains([]string{"select", "url_test", "fallback", "load_balance"}, group.Strategy) {
			return fmt.Errorf("代理组配置无效：%s", group.ID)
		}
		if group.MatcherType == "explicit" {
			ids, err := group.ExplicitMembers()
			if err != nil || ids == nil {
				return fmt.Errorf("代理组成员应为数组：%s", group.ID)
			}
			for _, id := range ids {
				if !ValidID(id) {
					return fmt.Errorf("代理组成员 ID 无效：%s", id)
				}
			}
		} else if group.MatcherType == "regex" {
			var expression string
			if len(group.Members) == 0 || group.Members[0] != '"' || json.Unmarshal(group.Members, &expression) != nil {
				return fmt.Errorf("代理组成员应为正则表达式：%s", group.ID)
			}
		} else {
			return fmt.Errorf("代理组筛选方式无效：%s", group.ID)
		}
	}
	for _, g := range d.Routing {
		if !ValidID(g.ID) {
			return fmt.Errorf("路由规则组 ID 无效：%s", g.ID)
		}
		for _, r := range g.Rules {
			if !ValidID(r.ID) || !ValidAction(r.Action) || !validConditions(r.Conditions, false) {
				return fmt.Errorf("路由规则无效：%s", r.ID)
			}
			for _, client := range r.Clients {
				if client != "all" && !ValidClient(client) {
					return fmt.Errorf("规则客户端无效：%s", client)
				}
			}
		}
	}
	for _, upstream := range d.DNS.Upstreams {
		if !ValidID(upstream.ID) || upstream.Address == "" {
			return fmt.Errorf("DNS 上游无效：%s", upstream.ID)
		}
	}
	if d.DNS.FallbackUpstream != nil && !ValidID(*d.DNS.FallbackUpstream) {
		return fmt.Errorf("DNS 默认上游无效")
	}
	for _, g := range d.DNS.Rules {
		if !ValidID(g.ID) {
			return fmt.Errorf("DNS 规则组 ID 无效：%s", g.ID)
		}
		for _, r := range g.Rules {
			if !ValidID(r.ID) || r.Action == "" || !validConditions(r.Conditions, true) {
				return fmt.Errorf("DNS 规则无效：%s", r.ID)
			}
		}
	}
	for _, template := range d.Templates {
		if !ValidClient(template.ClientType) {
			return fmt.Errorf("模板客户端无效：%s", template.ClientType)
		}
	}
	return nil
}

func validConditions(conditions []Condition, dns bool) bool {
	if len(conditions) == 0 {
		return false
	}
	for _, c := range conditions {
		if c.Value == "" {
			return false
		}
		switch c.Type {
		case "domain_full", "domain_suffix", "domain_keyword", "domain_regex", "geosite":
		case "qtype":
			if !dns {
				return false
			}
		case "ip_cidr", "geoip", "ip_version", "l4_proto", "dst_port", "process_name":
			if dns {
				return false
			}
		default:
			return false
		}
	}
	return true
}
