package routerworkbench

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var Extensions = map[string]string{
	"clash": "yaml", "xray": "json", "v2ray-rules": "json", "v2ray-links": "txt", "dae": "dae", "shadowrocket": "conf",
}

//go:embed templates/*.txt
var templates embed.FS

func DefaultTemplates() map[string]string {
	result := make(map[string]string, 4)
	for _, name := range []string{"clash", "xray", "dae", "shadowrocket"} {
		data, _ := templates.ReadFile("templates/" + name + ".txt")
		result[name] = string(data)
	}
	return result
}

type renderContext struct {
	Draft
	target, client, platform, baseURL, token string
	geo                                      *GeoSource
	members                                  map[string][]Node
	known, unavailable                       map[string]bool
	warnings                                 []Warning
}

func SelectNodes(profile Profile, pool []Node) []Node {
	selected := []Node{}
	if profile.UseAllPanelNodes {
		for _, node := range pool {
			if node.Source == "panel" && node.Enabled {
				selected = append(selected, node)
			}
		}
	}
	index := map[string]Node{}
	for _, node := range pool {
		index[node.ID] = node
	}
	for _, id := range profile.NodeIDs {
		if node, ok := index[id]; ok && (!profile.UseAllPanelNodes || node.Source == "custom") {
			selected = append(selected, node)
			delete(index, id)
		}
	}
	return selected
}

func Render(d Draft, pool []Node, geo *GeoSource, target, platform, baseURL, token string) Preview {
	d.Normalize()
	ctx := renderContext{
		Draft: d, target: target, client: target, platform: platform, baseURL: strings.TrimRight(baseURL, "/"),
		token: token, geo: geo, members: map[string][]Node{}, known: map[string]bool{}, unavailable: map[string]bool{},
	}
	if target == "v2ray-rules" || target == "v2ray-links" {
		ctx.client = "xray"
	}
	if ctx.platform == "" {
		ctx.platform = DefaultPlatform(target)
	}
	for _, node := range pool {
		ctx.known[node.ID] = true
		ctx.unavailable["node:"+node.ID] = true
	}
	ctx.Nodes = []Node{}
	for _, node := range SelectNodes(d.Profile, pool) {
		if !node.Enabled || (!contains(node.Platforms, "all") && !contains(node.Platforms, ctx.platform)) ||
			(node.IsLocalOnly && ctx.platform != "linux" && ctx.platform != "windows") {
			ctx.warnings = append(ctx.warnings, Warning{Code: "node-scope",
				Message:  fmt.Sprintf("节点 %s 已禁用或不适用于 %s", node.ID, ctx.platform),
				Location: &Location{Tab: "nodes", EntityID: Ptr(node.ID)}})
			continue
		}
		if node.Protocol == "wireguard" && (ctx.client == "dae" || ctx.client == "shadowrocket") {
			ctx.warn("node-unsupported", fmt.Sprintf("%s 跳过节点 %s 的 %s 协议", ctx.client, node.ID, node.Protocol), "")
			continue
		}
		delete(ctx.unavailable, "node:"+node.ID)
		ctx.Nodes = append(ctx.Nodes, node)
	}
	if token != "" {
		// An account's pool contains only authorized panel nodes. References to
		// excluded panel nodes are unavailable for this render.
		mark := func(id string) {
			if strings.HasPrefix(id, "tp-") && !ctx.known[id] {
				ctx.known[id] = true
				ctx.unavailable["node:"+id] = true
			}
		}
		for _, id := range d.Profile.NodeIDs {
			mark(id)
		}
		for _, g := range d.Groups {
			if g.MatcherType == "explicit" {
				ids, _ := g.ExplicitMembers()
				for _, id := range ids {
					mark(id)
				}
			}
		}
		for _, g := range d.Routing {
			for _, r := range g.Rules {
				if id, ok := nodeAction(r.Action); ok {
					mark(id)
				}
			}
		}
		if id, ok := nodeAction(d.Profile.RoutingFallback); ok {
			mark(id)
		}
	}
	ctx.Groups = append([]ProxyGroup{}, d.Groups...)
	sort.SliceStable(ctx.Groups, func(i, j int) bool { return ctx.Groups[i].SortOrder < ctx.Groups[j].SortOrder })
	for _, group := range ctx.Groups {
		members, err := groupMembers(group, ctx.Nodes)
		ctx.members[group.ID] = members
		if len(members) > 0 {
			continue
		}
		ctx.unavailable["group:"+group.ID] = true
		code, message := "empty-group", "没有可用节点"
		if err != nil {
			code, message = "group-matcher", "的筛选条件无效"
		}
		ctx.warnings = append(ctx.warnings, Warning{Code: code, Message: "代理组 " + group.ID + " " + message,
			Location: &Location{Tab: "groups", EntityID: Ptr(group.ID)}})
	}
	ctx.Routing = []RuleGroup{}
	for _, group := range orderedRoutes(d.Routing) {
		if !group.Enabled && ctx.client != "dae" {
			continue
		}
		rules := []Rule{}
		for _, r := range group.Rules {
			if !contains(r.Clients, "all") && !contains(r.Clients, ctx.client) {
				continue
			}
			if group.Enabled && r.Enabled && ctx.unavailable[r.Action] {
				ctx.warnings = append(ctx.warnings, Warning{Code: "rule-scope", RuleID: Ptr(r.ID),
					Message:  fmt.Sprintf("已跳过规则 %s，目标 %s 在此平台不可用", r.ID, r.Action),
					Location: &Location{Tab: "routing", GroupID: Ptr(group.ID), RuleID: Ptr(r.ID)}})
				continue
			}
			if r.Enabled || ctx.client == "dae" {
				rules = append(rules, r)
			}
		}
		group.Rules = rules
		ctx.Routing = append(ctx.Routing, group)
	}

	var content, mime string
	var values map[string]string
	var configs []map[string]any
	var err error
	switch ctx.client {
	case "clash":
		mime = "application/yaml"
		values, err = ctx.compileClash()
	case "dae":
		mime = "text/plain"
		values = ctx.compileDAE()
	case "shadowrocket":
		mime = "text/plain"
		values = ctx.compileShadowrocket()
	case "xray":
		mime = "application/json"
		content, configs, err = ctx.compileXray()
		if target == "v2ray-links" {
			mime = "text/plain"
		}
	default:
		err = fmt.Errorf("订阅目标无效")
	}
	var location *Location
	if err == nil && (values != nil || configs != nil) {
		template := d.DefaultTemplates[ctx.client]
		for _, override := range d.Templates {
			if override.Enabled && override.ClientType == ctx.client {
				template = override.TemplateContent
				location = &Location{Tab: "geo", EntityID: Ptr("template:" + ctx.client)}
				break
			}
		}
		if configs != nil {
			content, err = renderXrayTemplate(template, configs)
		} else {
			content, err = substitute(template, values)
		}
	}
	ctx.geoWarnings()
	ctx.locateWarnings()
	diagnostics := []Diagnostic{}
	if err != nil {
		diagnostics = append(diagnostics, Diagnostic{Message: "模板或编译错误：" + err.Error(), Location: location})
	} else {
		diagnostics = ctx.references()
		for _, message := range validateOutput(target, content) {
			diagnostics = append(diagnostics, Diagnostic{Message: message, Location: location})
		}
	}
	messages := make([]string, 0, len(diagnostics))
	for _, diagnostic := range diagnostics {
		messages = append(messages, diagnostic.Message)
	}
	return Preview{Content: content, MediaType: mime, Valid: len(diagnostics) == 0, ValidationErrors: messages,
		ValidationDiagnostics: diagnostics, Warnings: Array(ctx.warnings)}
}

func DefaultPlatform(target string) string {
	if target == "shadowrocket" {
		return "ios"
	}
	return "linux"
}

func groupMembers(group ProxyGroup, nodes []Node) ([]Node, error) {
	members := []Node{}
	if group.MatcherType == "regex" {
		var expression string
		if err := json.Unmarshal(group.Members, &expression); err != nil {
			return nil, err
		}
		re, err := regexp.Compile(expression)
		if err != nil {
			return nil, err
		}
		for _, node := range nodes {
			if re.MatchString(node.Name) {
				members = append(members, node)
			}
		}
		return members, nil
	}
	ids, err := group.ExplicitMembers()
	if err != nil || group.MatcherType != "explicit" {
		return nil, fmt.Errorf("代理组成员格式无效")
	}
	byID := map[string]Node{}
	for _, node := range nodes {
		byID[node.ID] = node
	}
	for _, id := range ids {
		if node, ok := byID[id]; ok {
			members = append(members, node)
			delete(byID, id)
		}
	}
	return members, nil
}

var variable = regexp.MustCompile(`{{\s*(.*?)\s*}}`)

func substitute(template string, values map[string]string) (string, error) {
	var missing string
	result := variable.ReplaceAllStringFunc(template, func(match string) string {
		name := variable.FindStringSubmatch(match)[1]
		value, ok := values[name]
		if !ok {
			missing = name
		}
		return value
	})
	if missing != "" || strings.Contains(template, "{%") || strings.Contains(variable.ReplaceAllString(template, ""), "{{") {
		return "", fmt.Errorf("无效模板表达式 %q", missing)
	}
	return result, nil
}

func (ctx *renderContext) warn(code, message, ruleID string) {
	w := Warning{Code: code, Message: message}
	if ruleID != "" {
		w.RuleID = Ptr(ruleID)
	}
	ctx.warnings = append(ctx.warnings, w)
}

func (ctx renderContext) fallback() string {
	action := ctx.Profile.RoutingFallback
	if ctx.unavailable[action] {
		return "direct"
	}
	return action
}

func orderedRoutes(routes []RuleGroup) []RuleGroup {
	result := append([]RuleGroup{}, routes...)
	sort.SliceStable(result, func(i, j int) bool { return result[i].Priority < result[j].Priority })
	return result
}

func orderedDNS(groups []DNSRuleGroup) []DNSRuleGroup {
	result := append([]DNSRuleGroup{}, groups...)
	sort.SliceStable(result, func(i, j int) bool { return result[i].Priority < result[j].Priority })
	return result
}

func (ctx renderContext) routes() []Rule {
	var rules []Rule
	for _, group := range ctx.Routing {
		if group.Enabled {
			for _, r := range group.Rules {
				if r.Enabled {
					rules = append(rules, r)
				}
			}
		}
	}
	return rules
}

func (d DNSConfig) enabledRules() []DNSRule {
	var rules []DNSRule
	for _, group := range orderedDNS(d.Rules) {
		if group.Enabled {
			for _, r := range group.Rules {
				if r.Enabled {
					rules = append(rules, r)
				}
			}
		}
	}
	return rules
}

func (d DNSConfig) upstreams() map[string]string {
	result := map[string]string{}
	for _, upstream := range d.Upstreams {
		result[upstream.ID] = upstream.Address
	}
	return result
}

func aaaaReject(rule DNSRule) bool {
	return rule.Action == "reject" && len(rule.Conditions) == 1 && rule.Conditions[0].Type == "qtype" &&
		strings.EqualFold(rule.Conditions[0].Value, "aaaa") && !rule.Conditions[0].Negate
}

func conditionValues(c Condition) []string {
	if c.Type == "domain_regex" {
		return []string{c.Value}
	}
	values := strings.Split(c.Value, ",")
	for i := range values {
		values[i] = strings.TrimSpace(values[i])
	}
	return values
}

func negativeIPv4GeoIP(rule Rule) (Condition, bool) {
	if len(rule.Conditions) == 2 {
		first, second := rule.Conditions[0], rule.Conditions[1]
		if first.Type == "geoip" {
			first, second = second, first
		}
		if first.Type == "ip_version" && first.Value == "4" && !first.Negate && second.Type == "geoip" && second.Negate {
			return second, true
		}
	}
	return Condition{}, false
}

func stringSet(values []string) map[string]bool {
	s := make(map[string]bool, len(values))
	for _, value := range values {
		s[value] = true
	}
	return s
}

func (ctx renderContext) groupNames(reserved []string) map[string]bool {
	names := stringSet(reserved)
	for _, group := range ctx.Groups {
		names[group.ID] = true
	}
	return names
}

func displayNames(nodes []Node, used map[string]bool, clean func(string) string) map[string]string {
	candidates, original := map[string]string{}, map[string]bool{}
	ids := make([]string, 0, len(nodes))
	for _, node := range nodes {
		name := strings.TrimSpace(clean(node.Name))
		if name == "" {
			name = node.ID
		}
		candidates[node.ID], original[name] = name, true
		ids = append(ids, node.ID)
	}
	sort.Strings(ids)
	result := map[string]string{}
	for _, id := range ids {
		base := candidates[id]
		name := base
		for used[name] || (name != base && original[name]) {
			name += " (" + id + ")"
		}
		result[id], used[name] = name, true
	}
	return result
}

func policy(action string, nodes map[string]string, direct, block string) string {
	switch action {
	case "direct", "must_direct":
		return direct
	case "block":
		return block
	}
	kind, id, _ := strings.Cut(action, ":")
	if kind == "group" {
		return id
	}
	if name := nodes[id]; name != "" {
		return name
	}
	return action
}

func network(value string) (netip.Prefix, error) {
	if addr, err := netip.ParseAddr(value); err == nil {
		return netip.PrefixFrom(addr, addr.BitLen()), nil
	}
	prefix, err := netip.ParsePrefix(value)
	return prefix.Masked(), err
}

func ipFamily(value string) (string, error) {
	switch value {
	case "4":
		return "0.0.0.0/0", nil
	case "6":
		return "::/0", nil
	default:
		return "", fmt.Errorf("IP 版本无效")
	}
}

func param(params map[string]any, key, fallback string) string {
	if value, ok := params[key]; ok && value != nil {
		return fmt.Sprint(value)
	}
	return fallback
}

func option(params map[string]any, key string, fallback any) any {
	if value, ok := params[key]; ok && value != nil {
		return value
	}
	return fallback
}

func nodeURI(node Node, name string) string {
	p := node.Params
	switch node.Protocol {
	case "wireguard":
		return ""
	case "vmess":
		fields := map[string]any{"v": "2", "ps": name, "add": node.Server, "port": strconv.Itoa(node.Port),
			"id": param(p, "uuid", ""), "aid": option(p, "alterId", 0), "net": param(p, "type", "tcp"),
			"path": param(p, "path", ""), "host": param(p, "host", ""), "tls": param(p, "security", ""),
			"sni": param(p, "sni", ""), "scy": param(p, "cipher", "auto"), "fp": param(p, "fp", ""),
			"alpn": listParam(p["alpn"]), "allowInsecure": param(p, "allowInsecure", "false")}
		data, _ := json.Marshal(fields)
		return "vmess://" + base64.StdEncoding.EncodeToString(data)
	}
	u := url.URL{Scheme: node.Protocol, Host: net.JoinHostPort(strings.Trim(node.Server, "[]"), strconv.Itoa(node.Port)), Fragment: name}
	switch node.Protocol {
	case "ss":
		u.User = url.User(base64.RawURLEncoding.EncodeToString([]byte(param(p, "method", param(p, "cipher", "")) + ":" + param(p, "password", ""))))
	case "vless":
		u.User = url.User(param(p, "uuid", ""))
	case "trojan", "hysteria2":
		u.User = url.User(param(p, "password", ""))
	default:
		if user := param(p, "username", ""); user != "" {
			u.User = url.UserPassword(user, param(p, "password", ""))
		}
	}
	query := url.Values{}
	for key, value := range p {
		if contains([]string{"username", "password", "uuid", "method", "cipher", "network", "udp", "tls", "skip-cert-verify", "client-fingerprint", "obfs-password", "ports", "hop-interval", "packet-encoding", "udp-over-tcp", "udp-over-tcp-version", "allowInsecure"}, key) {
			continue
		}
		switch value := value.(type) {
		case string, bool, float64, int, uint, json.Number:
			query.Set(key, fmt.Sprint(value))
		}
	}
	if param(p, "allowInsecure", "") == "true" {
		query.Set("allowInsecure", "1")
	}
	if p["alpn"] != nil {
		query.Set("alpn", listParam(p["alpn"]))
	}
	if node.Protocol == "hysteria2" {
		if ports := param(p, "ports", ""); ports != "" {
			query.Set("mport", ports)
			query.Set("hopInterval", param(p, "hop-interval", "30"))
		}
		for _, speed := range []string{"up", "down"} {
			if value := param(p, speed, ""); value != "" {
				query.Del(speed)
				query.Set(speed+"mbps", value)
			}
		}
		if password := param(p, "obfs-password", ""); password != "" {
			query.Set("obfs-password", password)
		}
		if param(p, "allowInsecure", "") == "true" {
			query.Set("insecure", "1")
		}
	}
	u.RawQuery = query.Encode()
	return u.String()
}

func listParam(value any) string {
	switch items := value.(type) {
	case []string:
		return strings.Join(items, ",")
	case []any:
		parts := make([]string, 0, len(items))
		for _, item := range items {
			parts = append(parts, fmt.Sprint(item))
		}
		return strings.Join(parts, ",")
	case string:
		return items
	default:
		return ""
	}
}

func nodeAction(action string) (string, bool) {
	kind, id, ok := strings.Cut(action, ":")
	return id, ok && kind == "node"
}
