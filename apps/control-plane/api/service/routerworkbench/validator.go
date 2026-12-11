package routerworkbench

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

func (ctx renderContext) references() []Diagnostic {
	errors := []Diagnostic{}
	add := func(message string, location *Location) {
		errors = append(errors, Diagnostic{Message: message, Location: location})
	}
	for _, id := range ctx.Profile.NodeIDs {
		if !ctx.known[id] {
			add("Profile 引用了不存在的节点 "+id, &Location{Tab: "nodes", EntityID: Ptr(id)})
		}
	}
	groups := map[string]bool{}
	for _, group := range ctx.Groups {
		groups[group.ID] = true
		if group.MatcherType == "explicit" {
			ids, _ := group.ExplicitMembers()
			for _, id := range ids {
				if !ctx.known[id] {
					add(fmt.Sprintf("代理组 %s 引用了不存在的节点 %s", group.ID, id), &Location{Tab: "groups", EntityID: Ptr(group.ID)})
				}
			}
		}
	}
	checkAction := func(action, label string, location *Location) {
		kind, id, _ := strings.Cut(action, ":")
		if (kind == "group" && !groups[id]) || (kind == "node" && !ctx.known[id]) {
			add(label+"引用了不存在的目标 "+action, location)
		}
	}
	for _, group := range ctx.Routing {
		if group.Enabled {
			for _, rule := range group.Rules {
				if rule.Enabled {
					checkAction(rule.Action, "路由规则 "+rule.ID, &Location{Tab: "routing", GroupID: Ptr(group.ID), RuleID: Ptr(rule.ID)})
				}
			}
		}
	}
	checkAction(ctx.Profile.RoutingFallback, "路由默认动作", &Location{Tab: "routing", EntityID: Ptr("fallback")})
	upstreams := ctx.DNS.upstreams()
	knownUpstream := func(id string) bool { return id == "as-is" || id == "reject" || upstreams[id] != "" }
	for _, group := range ctx.DNS.Rules {
		if group.Enabled {
			for _, rule := range group.Rules {
				if rule.Enabled && !knownUpstream(rule.Action) {
					add(fmt.Sprintf("DNS 规则 %s 引用了不存在的上游 %s", rule.ID, rule.Action),
						&Location{Tab: "dns", GroupID: Ptr(group.ID), RuleID: Ptr(rule.ID)})
				}
			}
		}
	}
	if id := Value(ctx.DNS.FallbackUpstream); id != "" && !knownUpstream(id) {
		add("DNS 默认上游 "+id+" 不存在", &Location{Tab: "dns", EntityID: Ptr("fallback")})
	}
	if id := Value(ctx.Profile.GeoSourceID); id != "" && ctx.geo == nil {
		add("Profile 绑定的 Geo 源 "+id+" 不存在", &Location{Tab: "geo", EntityID: Ptr(id)})
	}
	return errors
}

func (ctx *renderContext) geoWarnings() {
	if ctx.geo == nil || ctx.geo.LastSyncedAt == nil {
		return
	}
	tags := map[string]map[string]bool{"geosite": stringSet(ctx.geo.AvailableGeoSiteTags), "geoip": stringSet(ctx.geo.AvailableGeoIPTags)}
	check := func(id string, conditions []Condition) {
		for _, c := range conditions {
			if available := tags[c.Type]; available != nil {
				for _, value := range conditionValues(c) {
					if !available[strings.ToLower(value)] {
						ctx.warn("geo-tag", fmt.Sprintf("Geo 源 %s 中没有 %s:%s", ctx.geo.Name, c.Type, value), id)
					}
				}
			}
		}
	}
	for _, rule := range ctx.routes() {
		check(rule.ID, rule.Conditions)
	}
	for _, rule := range ctx.DNS.enabledRules() {
		check(rule.ID, rule.Conditions)
	}
}

func (ctx *renderContext) locateWarnings() {
	locations := map[string]*Location{}
	for _, group := range ctx.Routing {
		for _, rule := range group.Rules {
			locations[rule.ID] = &Location{Tab: "routing", GroupID: Ptr(group.ID), RuleID: Ptr(rule.ID)}
		}
	}
	for _, group := range ctx.DNS.Rules {
		for _, rule := range group.Rules {
			locations[rule.ID] = &Location{Tab: "dns", GroupID: Ptr(group.ID), RuleID: Ptr(rule.ID)}
		}
	}
	for i := range ctx.warnings {
		if w := &ctx.warnings[i]; w.Location == nil && w.RuleID != nil {
			w.Location = locations[*w.RuleID]
		}
	}
}

func validateOutput(target, content string) []string {
	switch target {
	case "clash":
		return validateClash(content)
	case "xray", "v2ray-rules":
		return validateXray(content, target == "v2ray-rules")
	case "v2ray-links":
		decoded, err := base64.StdEncoding.Strict().DecodeString(content)
		if err != nil || !utf8.Valid(decoded) || strings.ContainsAny(content, "\r\n") {
			return []string{"v2ray-links 输出无法解析或结构无效"}
		}
	case "dae":
		return validateDAE(content)
	case "shadowrocket":
		return validateShadowrocket(content)
	}
	return nil
}

func policyReferences(rules []string, known map[string]bool) []string {
	var errors []string
	for _, line := range rules {
		fields := strings.Split(strings.TrimSuffix(line, ",no-resolve"), ",")
		if len(fields) < 2 {
			errors = append(errors, "无法解析输出规则 "+line)
		} else if target := strings.TrimSpace(fields[len(fields)-1]); !known[target] {
			errors = append(errors, "输出规则引用不存在的策略 "+target)
		}
	}
	return errors
}

func validateClash(content string) []string {
	type policy struct {
		Name    string
		Proxies []string
	}
	var config struct {
		Proxies []policy
		Groups  []policy `yaml:"proxy-groups"`
		Rules   []string
	}
	decoder := yaml.NewDecoder(strings.NewReader(content))
	if err := decoder.Decode(&config); err != nil || decoder.Decode(new(yaml.Node)) != io.EOF {
		return []string{"clash 输出无法解析或结构无效"}
	}
	if config.Proxies == nil || config.Groups == nil || config.Rules == nil {
		return []string{"Mihomo 配置缺少 proxies、proxy-groups 或 rules"}
	}
	names := stringSet(clashPolicies)
	for _, item := range append(config.Proxies, config.Groups...) {
		if item.Name == "" {
			return []string{"Mihomo 节点或代理组缺少 name"}
		}
		names[item.Name] = true
	}
	errors := policyReferences(config.Rules, names)
	for _, group := range config.Groups {
		for _, member := range group.Proxies {
			if !names[member] {
				errors = append(errors, fmt.Sprintf("Mihomo 代理组 %s 引用了不存在的成员 %s", group.Name, member))
			}
		}
	}
	return errors
}

func validateXray(content string, rulesOnly bool) []string {
	type tagged struct{ Tag string }
	var config []struct {
		OutboundTag *string
		Inbounds    []map[string]any
		Log         map[string]any
		Outbounds   []tagged
		DNS         map[string]any
		Routing     *struct {
			Balancers []tagged
			Rules     []struct {
				OutboundTag *string
				BalancerTag *string
			}
		}
	}
	if err := json.Unmarshal([]byte(content), &config); err != nil || config == nil {
		return []string{"Xray 或 RulesItem 配置应为 JSON 对象数组"}
	}
	if rulesOnly {
		for _, entry := range config {
			if entry.OutboundTag == nil {
				return []string{"RulesItem 缺少 outboundTag"}
			}
		}
		return nil
	}
	if len(config) == 0 {
		return []string{"Xray 配置数组为空"}
	}
	var errors []string
	seen := map[string]bool{}
	add := func(message string) {
		if !seen[message] {
			errors = append(errors, message)
			seen[message] = true
		}
	}
	for i, entry := range config {
		if entry.Inbounds == nil || entry.Outbounds == nil || entry.DNS == nil || entry.Routing == nil {
			add(fmt.Sprintf("第 %d 份 Xray 配置缺少 inbounds、outbounds、dns 或 routing", i+1))
			continue
		}
		outbounds, balancers := map[string]bool{}, map[string]bool{}
		for _, item := range entry.Outbounds {
			outbounds[item.Tag] = true
		}
		for _, item := range entry.Routing.Balancers {
			balancers[item.Tag] = true
		}
		for _, rule := range entry.Routing.Rules {
			if rule.OutboundTag != nil && !outbounds[*rule.OutboundTag] {
				add("Xray 规则引用不存在的出口 " + *rule.OutboundTag)
			}
			if rule.BalancerTag != nil && !balancers[*rule.BalancerTag] {
				add("Xray 规则引用不存在的均衡组 " + *rule.BalancerTag)
			}
		}
	}
	return errors
}

func validateShadowrocket(content string) []string {
	sections := map[string][]string{}
	section := ""
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]"):
			section = line[1 : len(line)-1]
			if _, exists := sections[section]; !exists {
				sections[section] = nil
			}
		case section != "" && line != "" && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, ";"):
			sections[section] = append(sections[section], line)
		}
	}
	for _, name := range []string{"General", "Proxy", "Proxy Group", "Rule"} {
		if _, ok := sections[name]; !ok {
			return []string{"Shadowrocket 配置缺少必要的段"}
		}
	}
	policies := stringSet(shadowrocketPolicies)
	for _, section := range []string{"Proxy", "Proxy Group"} {
		for _, line := range sections[section] {
			name, _, ok := strings.Cut(line, "=")
			if !ok || strings.TrimSpace(name) == "" {
				return []string{"Shadowrocket 节点或代理组缺少名称"}
			}
			policies[strings.TrimSpace(name)] = true
		}
	}
	return policyReferences(sections["Rule"], policies)
}

var daeQuotedOrComment = regexp.MustCompile(`'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|#[^\n]*`)
var daeTokens = regexp.MustCompile(`([A-Za-z0-9_.-]+)\s*\{|[{}()]`)
var daeGroupBlock = regexp.MustCompile(`(?ms)^\s*group\s*\{(.*?)^\}`)
var daeRouteBlock = regexp.MustCompile(`(?m)^routing\s*\{([^}]*)`)
var daeTargets = regexp.MustCompile(`(?:->|fallback:)\s*([\w.-]+)`)

func validateDAE(content string) []string {
	clean := daeQuotedOrComment.ReplaceAllString(content, "")
	if strings.ContainsAny(clean, "'\"") {
		return []string{"dae 配置包含未闭合的引号"}
	}
	var stack []string
	blocks := map[string]bool{}
	for _, item := range daeTokens.FindAllStringSubmatch(clean, -1) {
		token := item[0]
		if item[1] != "" {
			if len(stack) == 0 {
				blocks[item[1]] = true
			}
			token = "{"
		}
		switch token {
		case "{", "(":
			stack = append(stack, token)
		case "}", ")":
			if len(stack) == 0 || (stack[len(stack)-1] == "{") != (token == "}") {
				return []string{"dae 配置的括号未配对"}
			}
			stack = stack[:len(stack)-1]
		}
	}
	required := []string{"global", "node", "group", "dns", "routing"}
	for _, block := range required {
		if len(stack) != 0 || !blocks[block] {
			return []string{"dae 配置缺少必要的顶层块或存在未关闭的括号"}
		}
	}
	policies := stringSet(daePolicies)
	if match := daeGroupBlock.FindStringSubmatch(clean); match != nil {
		for _, item := range daeTokens.FindAllStringSubmatch(match[1], -1) {
			if item[1] != "" {
				policies[item[1]] = true
			}
		}
	}
	var errors []string
	// DNS contains its own routing block. Traffic routing starts at column one.
	route := daeRouteBlock.FindStringSubmatch(clean)
	if route != nil {
		for _, ref := range daeTargets.FindAllStringSubmatch(route[1], -1) {
			if !policies[ref[1]] {
				errors = append(errors, "dae 规则引用不存在的代理组 "+ref[1])
				policies[ref[1]] = true
			}
		}
	}
	return errors
}
