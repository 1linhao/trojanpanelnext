package routerworkbench

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var (
	daeHeader     = regexp.MustCompile(`^#\s*\[(-?\d+)\]\s*(.*)$`)
	daeBlockOpen  = regexp.MustCompile(`^([A-Za-z0-9_.-]+)\s*\{$`)
	daeCondition  = regexp.MustCompile(`^(!?)\s*(\w+)\((.*)\)$`)
	daeArguments  = regexp.MustCompile(`'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|[^'",]+`)
	daeURI        = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*://`)
	daeNameFilter = regexp.MustCompile(`^name\((.*)\)$`)
)

type daeLine struct {
	number int
	text   string
}

type DAEImport struct {
	Draft    Draft     `json:"draft_ir"`
	Warnings []Warning `json:"warnings"`
}

func (result *DAEImport) warn(number int, message string) {
	result.Warnings = append(result.Warnings, Warning{Code: "dae-import", Message: fmt.Sprintf("第 %d 行：%s", number, message)})
}

func ParseDAE(text, profileID, name string) DAEImport {
	result := DAEImport{Draft: Draft{Profile: Profile{ID: profileID, Name: name, RoutingFallback: "direct"}}, Warnings: []Warning{}}
	draft := &result.Draft
	draft.Normalize()
	sections := map[string][]daeLine{}
	var stack, groupOrder []string
	allowed := stringSet([]string{"node", "group", "routing", "global", "dns", "dns/upstream", "dns/routing", "dns/routing/request", "dns/routing/response"})
	lines := strings.Split(text, "\n")
	for i, raw := range lines {
		number, line := i+1, strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		section := strings.Join(stack, "/")
		if match := daeBlockOpen.FindStringSubmatch(line); match != nil {
			stack = append(stack, match[1])
			key := strings.Join(stack, "/")
			group := len(stack) == 2 && stack[0] == "group"
			if allowed[key] || group {
				if _, exists := sections[key]; !exists {
					sections[key] = nil
					if group {
						groupOrder = append(groupOrder, key)
					}
				}
			} else if _, exists := sections[section]; exists || section == "" {
				result.warn(number, "跳过不支持的配置段 "+match[1])
			}
		} else if line == "}" {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			} else {
				result.warn(number, "没有与结束括号对应的配置段")
			}
		} else if _, exists := sections[section]; exists {
			sections[section] = append(sections[section], daeLine{number, line})
		} else if section == "" && !strings.HasPrefix(line, "#") {
			result.warn(number, "跳过配置段外的内容")
		}
	}
	if len(stack) > 0 {
		result.warn(len(lines), "配置段缺少结束括号")
	}
	labels, nodeIDs, groupIDs := map[string]string{}, map[string]bool{}, map[string]bool{}
	for _, line := range sections["node"] {
		if strings.HasPrefix(line.text, "#") {
			continue
		}
		node, err := parseDAENode(line)
		if err != nil {
			result.warn(line.number, "跳过无法解析的节点 URI")
			continue
		}
		if nodeIDs[node.ID] {
			result.warn(line.number, "跳过重复节点 "+node.ID)
			continue
		}
		draft.Nodes = append(draft.Nodes, node)
		draft.Profile.NodeIDs = append(draft.Profile.NodeIDs, node.ID)
		labels[node.Name], nodeIDs[node.ID] = node.ID, true
	}
	for _, section := range groupOrder {
		group, err := parseDAEGroup(strings.TrimPrefix(section, "group/"), sections[section], len(draft.Groups), labels)
		if err != nil {
			number := 1
			if lines := sections[section]; len(lines) > 0 {
				number = lines[0].number
			}
			result.warn(number, err.Error())
			continue
		}
		draft.Groups = append(draft.Groups, group)
		groupIDs[group.ID] = true
	}
	for _, line := range sections["dns/upstream"] {
		if strings.HasPrefix(line.text, "#") {
			continue
		}
		id, address, err := daeAssignment(line.text)
		if err != nil || !ValidID(id) {
			result.warn(line.number, "跳过无法解析的 DNS 上游")
		} else {
			draft.DNS.Upstreams = append(draft.DNS.Upstreams, DNSUpstream{ID: id, Address: address})
		}
	}
	result.importDAERouting(sections["routing"], nodeIDs, groupIDs)
	result.importDAEDNS(sections["dns/routing/request"])
	return result
}

func daeUnquote(text string) string {
	text = strings.TrimSpace(text)
	if len(text) > 1 && text[0] == text[len(text)-1] && (text[0] == '\'' || text[0] == '"') {
		quote := string(text[0])
		return strings.NewReplacer(`\n`, "\n", `\`+quote, quote, `\\`, `\`).Replace(text[1 : len(text)-1])
	}
	return text
}

func daeArgs(text string) []string {
	var args []string
	end := 0
	value := ""
	for _, match := range daeArguments.FindAllStringIndex(text, -1) {
		if strings.Contains(text[end:match[0]], ",") {
			args = append(args, strings.TrimSpace(value))
			value = ""
		}
		value += text[match[0]:match[1]]
		end = match[1]
	}
	return append(args, strings.TrimSpace(value))
}

func daeAssignment(text string) (string, string, error) {
	key, value, ok := strings.Cut(text, ":")
	if !ok || strings.TrimSpace(value) == "" {
		return "", "", fmt.Errorf("预期键值配置")
	}
	return strings.TrimSpace(key), daeUnquote(value), nil
}

func decodeShare(value string) ([]byte, error) {
	for _, encoding := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
		if data, err := encoding.DecodeString(strings.TrimRight(value, "=")); err == nil {
			return data, nil
		}
	}
	return nil, fmt.Errorf("节点凭证编码无效")
}

func parseDAENode(line daeLine) (Node, error) {
	id, value := fmt.Sprintf("node-%d", line.number), daeUnquote(line.text)
	named := !daeURI.MatchString(value)
	if named {
		var err error
		id, value, err = daeAssignment(line.text)
		if err != nil {
			return Node{}, err
		}
	}
	u, err := url.Parse(value)
	if err != nil || !ValidID(id) || strings.HasPrefix(id, "tp-") {
		return Node{}, fmt.Errorf("节点 URI 无效")
	}
	protocol := u.Scheme
	switch protocol {
	case "socks":
		protocol = "socks5"
	case "hy2":
		protocol = "hysteria2"
	}
	if !ValidProtocol(protocol) {
		return Node{}, fmt.Errorf("节点协议无效")
	}
	label := id
	if !named && u.Fragment != "" {
		label = u.Fragment
	}
	p := map[string]any{}
	for k, v := range u.Query() {
		p[k] = v[len(v)-1]
	}
	host, port := u.Hostname(), u.Port()
	if protocol == "vmess" && u.User == nil && port == "" {
		data, err := decodeShare(strings.TrimPrefix(strings.SplitN(value, "#", 2)[0], "vmess://"))
		if err != nil {
			return Node{}, err
		}
		var share map[string]any
		if err := json.Unmarshal(data, &share); err != nil {
			return Node{}, err
		}
		host, port = param(share, "add", ""), param(share, "port", "")
		if !named {
			label = param(share, "ps", label)
		}
		for key, field := range map[string]string{"id": "uuid", "aid": "alterId", "net": "type", "host": "host", "path": "path", "tls": "security", "sni": "sni", "scy": "cipher", "alpn": "alpn", "fp": "fp"} {
			if share[key] != nil {
				p[field] = share[key]
			}
		}
		if aid, ok := p["alterId"].(string); ok {
			p["alterId"], _ = strconv.Atoi(aid)
		}
	} else if u.User != nil {
		user := u.User.Username()
		password, hasPassword := u.User.Password()
		switch protocol {
		case "trojan", "hysteria2":
			p["password"] = user
		case "vless", "vmess":
			p["uuid"] = user
		case "ss":
			if !hasPassword {
				decoded, err := decodeShare(user)
				if err != nil {
					return Node{}, err
				}
				user, password, hasPassword = strings.Cut(string(decoded), ":")
			}
			p["method"] = user
		default:
			p["username"] = user
		}
		if hasPassword {
			p["password"] = password
		}
	}
	number, err := strconv.Atoi(port)
	if host == "" || err != nil || number < 1 || number > 65535 {
		return Node{}, fmt.Errorf("节点 URI 缺少主机或端口")
	}
	ip, _ := netip.ParseAddr(host)
	return Node{ID: id, Name: label, Source: "custom", Protocol: protocol, Server: host, Port: number, Params: p,
		IsLocalOnly: host == "localhost" || ip.IsLoopback(), Platforms: []string{"all"}, Enabled: true}, nil
}

func parseDAEGroup(id string, lines []daeLine, order int, nodes map[string]string) (ProxyGroup, error) {
	group := ProxyGroup{ID: id, Name: id, Strategy: "select", MatcherType: "explicit", IntervalSec: 300, SortOrder: order, Members: json.RawMessage("[]")}
	if !ValidID(id) {
		return group, fmt.Errorf("代理组 ID 无效")
	}
	strategies := map[string]string{"fixed": "select", "random": "load_balance", "min": "url_test", "min_avg10": "url_test", "min_moving_avg": "url_test"}
	for _, line := range lines {
		if strings.HasPrefix(line.text, "#") {
			continue
		}
		key, value, err := daeAssignment(line.text)
		if err != nil {
			return group, err
		}
		switch key {
		case "policy":
			policy, _, _ := strings.Cut(value, "(")
			group.Strategy = strategies[policy]
			if group.Strategy == "" {
				return group, fmt.Errorf("不支持的 dae 代理组策略")
			}
		case "filter":
			match := daeNameFilter.FindStringSubmatch(value)
			if match == nil {
				return group, fmt.Errorf("不支持的 dae 代理组筛选条件")
			}
			args := daeArgs(match[1])
			if len(args) == 1 && strings.HasPrefix(args[0], "regex:") {
				group.MatcherType = "regex"
				group.Members, _ = json.Marshal(daeUnquote(strings.TrimPrefix(args[0], "regex:")))
			} else {
				group.MatcherType = "explicit"
				members := []string{}
				for _, arg := range args {
					label := daeUnquote(arg)
					if id := nodes[label]; id != "" {
						label = id
					}
					if !ValidID(label) {
						return group, fmt.Errorf("无效 dae 节点引用")
					}
					members = append(members, label)
				}
				group.Members, _ = json.Marshal(members)
			}
		default:
			return group, fmt.Errorf("不支持的 dae 代理组配置")
		}
	}
	return group, nil
}

func daeArgument(function, argument string) (string, string) {
	switch function {
	case "domain", "qname":
		prefix, value, ok := strings.Cut(argument, ":")
		if ok {
			switch prefix {
			case "full", "suffix", "keyword", "regex":
				return "domain_" + prefix, daeUnquote(value)
			case "geosite":
				return "geosite", daeUnquote(value)
			}
		}
		return "domain_full", daeUnquote(argument)
	case "dip":
		if strings.HasPrefix(argument, "geoip:") {
			return "geoip", daeUnquote(strings.TrimPrefix(argument, "geoip:"))
		}
		return "ip_cidr", daeUnquote(argument)
	case "qtype":
		return "qtype", strings.ToLower(daeUnquote(argument))
	}
	return map[string]string{"ipversion": "ip_version", "l4proto": "l4_proto", "dport": "dst_port", "pname": "process_name"}[function], daeUnquote(argument)
}

var daeAnd = regexp.MustCompile(`'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|&&`)

func splitDAEConditions(text string) []string {
	start := 0
	var parts []string
	for _, pair := range daeAnd.FindAllStringIndex(text, -1) {
		if text[pair[0]:pair[1]] == "&&" {
			parts = append(parts, text[start:pair[0]])
			start = pair[1]
		}
	}
	return append(parts, text[start:])
}

func parseDAEConditions(text string, dns bool) ([]Condition, error) {
	parts := splitDAEConditions(text)
	conditions := make([]Condition, 0, len(parts))
	for _, part := range parts {
		m := daeCondition.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil {
			return nil, fmt.Errorf("无法解析 dae 条件")
		}
		var kind string
		var values []string
		for _, argument := range daeArgs(m[3]) {
			matchType, value := daeArgument(m[2], argument)
			if len(values) > 0 && kind != matchType {
				return nil, fmt.Errorf("暂不支持同一 dae 条件内混用枚举类型")
			}
			kind = matchType
			values = append(values, value)
		}
		conditions = append(conditions, Condition{Type: kind, Value: strings.Join(values, ","), Negate: m[1] == "!"})
	}
	if !validConditions(conditions, dns) {
		return nil, fmt.Errorf("不支持的 dae 条件")
	}
	return conditions, nil
}

func daeAction(target string, nodes, groups map[string]bool) string {
	if contains([]string{"block", "direct", "must_direct"}, target) {
		return target
	}
	if groups[target] || !nodes[target] {
		return "group:" + target
	}
	return "node:" + target
}

func daeRuleParts(line string) (enabled bool, text, conditions, target string) {
	enabled = !strings.HasPrefix(line, "#")
	text = strings.TrimSpace(strings.TrimPrefix(line, "#"))
	if offset := strings.LastIndex(text, "->"); offset >= 0 {
		conditions, target = text[:offset], strings.TrimSpace(text[offset+2:])
	}
	return
}

func (result *DAEImport) importDAERouting(lines []daeLine, nodes, groups map[string]bool) {
	group := RuleGroup{ID: "routing-default", Name: "默认", Enabled: true, Rules: []Rule{}}
	flush := func() {
		if len(group.Rules) > 0 || group.ID != "routing-default" {
			result.Draft.Routing = append(result.Draft.Routing, group)
		}
	}
	for _, line := range lines {
		if header := daeHeader.FindStringSubmatch(line.text); header != nil {
			flush()
			priority, _ := strconv.Atoi(header[1])
			group = RuleGroup{ID: fmt.Sprintf("routing-%d", line.number), Name: header[2], Priority: priority, Enabled: true, Rules: []Rule{}}
			continue
		}
		enabled, text, conditions, target := daeRuleParts(line.text)
		if enabled && strings.HasPrefix(text, "fallback:") {
			_, target, _ := daeAssignment(text)
			if action := daeAction(target, nodes, groups); ValidAction(action) {
				result.Draft.Profile.RoutingFallback = action
			} else {
				result.warn(line.number, "路由默认动作无效")
			}
		} else if target != "" {
			parsed, err := parseDAEConditions(conditions, false)
			action := daeAction(target, nodes, groups)
			if err != nil {
				result.warn(line.number, err.Error())
			} else if !ValidAction(action) {
				result.warn(line.number, "路由动作无效")
			} else {
				group.Rules = append(group.Rules, Rule{ID: fmt.Sprintf("route-%d", line.number), Enabled: enabled,
					Conditions: parsed, Action: action, Clients: []string{"all"}})
			}
		} else if enabled {
			result.warn(line.number, "无法解析 dae 路由规则")
		}
	}
	flush()
}

func (result *DAEImport) importDAEDNS(lines []daeLine) {
	dns := &result.Draft.DNS
	group := DNSRuleGroup{ID: "dns-default", Name: "默认 DNS 规则", Enabled: true, Rules: []DNSRule{}}
	flush := func() {
		if len(group.Rules) > 0 || group.ID != "dns-default" {
			dns.Rules = append(dns.Rules, group)
		}
	}
	for _, line := range lines {
		if header := daeHeader.FindStringSubmatch(line.text); header != nil {
			flush()
			priority, _ := strconv.Atoi(header[1])
			name := header[2]
			if name == "" {
				name = "DNS 规则"
			}
			group = DNSRuleGroup{ID: fmt.Sprintf("dns-group-%d", line.number), Name: name, Priority: priority, Enabled: true, Rules: []DNSRule{}}
			continue
		}
		enabled, text, conditions, target := daeRuleParts(line.text)
		if enabled && strings.HasPrefix(text, "fallback:") {
			_, fallback, _ := daeAssignment(text)
			if ValidID(fallback) {
				dns.FallbackUpstream = Ptr(fallback)
			} else {
				result.warn(line.number, "DNS 默认上游无效")
			}
		} else if target != "" {
			parsed, err := parseDAEConditions(conditions, true)
			if err != nil {
				result.warn(line.number, err.Error())
				continue
			}
			rule := DNSRule{ID: fmt.Sprintf("dns-%d", line.number), Enabled: enabled, Conditions: parsed, Action: target}
			group.Rules = append(group.Rules, rule)
			dns.DisableIPv6 = dns.DisableIPv6 || (enabled && aaaaReject(rule))
		} else if enabled {
			result.warn(line.number, "无法解析 dae DNS 规则")
		}
	}
	flush()
}
