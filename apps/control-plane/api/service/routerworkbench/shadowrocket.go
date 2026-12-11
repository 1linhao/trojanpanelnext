package routerworkbench

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

var shadowrocketPolicies = []string{"DIRECT", "REJECT", "REJECT-DROP", "REJECT-TINYGIF", "REJECT-NO-DROP", "PROXY"}

func shadowrocketProxy(node Node, name string) string {
	p := node.Params
	kind := node.Protocol
	security := param(p, "security", "")
	if security == "tls" {
		switch kind {
		case "http":
			kind = "https"
		case "socks5":
			kind = "socks5-tls"
		}
	}
	fields := []string{kind, node.Server, strconv.Itoa(node.Port)}
	password := param(p, "password", "")
	switch node.Protocol {
	case "ss":
		fields = append(fields, "method="+param(p, "method", param(p, "cipher", "")), "password="+password)
	case "vless", "vmess":
		fields = append(fields, "password="+param(p, "uuid", ""))
		if node.Protocol == "vmess" {
			fields = append(fields, "alterId="+param(p, "alterId", "0"), "method="+param(p, "cipher", "auto"))
		}
	case "socks5", "http":
		if user := param(p, "username", ""); user != "" {
			fields = append(fields, user, password)
		}
	case "hysteria2":
		fields = append(fields, "auth="+password, "udp=1")
		if obfs := param(p, "obfs-password", ""); obfs != "" {
			fields = append(fields, "obfsParam="+obfs)
		}
	default:
		fields = append(fields, "password="+password)
	}
	options := [][2]string{{"sni", "peer"}, {"flow", "flow"}, {"fp", "fp"}, {"pbk", "pbk"}, {"sid", "sid"}, {"spx", "spx"},
		{"obfs", "obfs"}, {"ports", "mport"}, {"hop-interval", "hopInterval"}, {"up", "upmbps"}, {"down", "downmbps"}}
	for _, entry := range options {
		if value := param(p, entry[0], ""); value != "" {
			fields = append(fields, entry[1]+"="+value)
		}
	}
	if param(p, "allowInsecure", "") == "true" {
		fields = append(fields, "allowInsecure=1")
	}
	if alpn := listParam(p["alpn"]); alpn != "" {
		fields = append(fields, "alpn="+strings.ReplaceAll(alpn, ",", "|"))
	}
	if security == "tls" || security == "reality" {
		fields = append(fields, "tls=true")
	}
	if param(p, "type", param(p, "network", "tcp")) == "ws" {
		fields = append(fields, "obfs=websocket", "obfs-host="+param(p, "host", node.Server), "obfs-uri="+param(p, "path", "/"))
	}
	return name + " = " + strings.Join(fields, ", ")
}

func (ctx renderContext) shadowGeo(kind, tag, action string) (string, error) {
	if ctx.geo == nil {
		if kind == "geoip" {
			return "GEOIP," + tag + "," + action + ",no-resolve", nil
		}
		return "", fmt.Errorf("Shadowrocket 的 GeoSite 规则需要绑定 Geo 源")
	}
	tag = url.PathEscape(tag)
	location := ctx.baseURL + "/api/auth/geo/sr/" + ctx.geo.ID + "/" + kind + "/" + tag + ".list"
	if template := Value(ctx.geo.ShadowrocketTemplate); template != "" {
		replacer := strings.NewReplacer("{kind}", kind, "{tag}", tag, "{source_id}", ctx.geo.ID)
		location = replacer.Replace(template)
		if strings.ContainsAny(location, "{}") {
			return "", fmt.Errorf("Shadowrocket Geo CDN 模板无法生成 URL")
		}
	}
	result := "RULE-SET," + location + "," + action
	if kind == "geoip" {
		result += ",no-resolve"
	}
	return result, nil
}

func (ctx renderContext) shadowRules(rule Rule, names map[string]string) ([]string, error) {
	action := policy(rule.Action, names, "DIRECT", "REJECT")
	if c, ok := negativeIPv4GeoIP(rule); ok {
		rules := []string{}
		for _, tag := range conditionValues(c) {
			line, err := ctx.shadowGeo("geoip", tag, "DIRECT")
			if err != nil {
				return nil, err
			}
			rules = append(rules, line)
		}
		return append(rules, "IP-CIDR,0.0.0.0/0,"+action+",no-resolve"), nil
	}
	if len(rule.Conditions) != 1 || rule.Conditions[0].Negate {
		return nil, fmt.Errorf("Shadowrocket 跳过不兼容的复合或取反条件")
	}
	c := rule.Conditions[0]
	var rules []string
	for _, value := range conditionValues(c) {
		switch c.Type {
		case "geoip", "geosite":
			line, err := ctx.shadowGeo(c.Type, value, action)
			if err != nil {
				return nil, err
			}
			rules = append(rules, line)
		case "ip_version", "ip_cidr":
			if c.Type == "ip_version" {
				var err error
				value, err = ipFamily(value)
				if err != nil {
					return nil, err
				}
			}
			line, err := ipRule(value)
			if err != nil {
				return nil, err
			}
			rules = append(rules, line+","+action+",no-resolve")
		case "dst_port":
			rules = append(rules, "DEST-PORT,"+value+","+action)
		default:
			if matcher := domainMatchers[c.Type]; matcher != "" {
				rules = append(rules, matcher+","+value+","+action)
			} else {
				return nil, fmt.Errorf("Shadowrocket 跳过不兼容的 %s 条件", c.Type)
			}
		}
	}
	return rules, nil
}

func (ctx *renderContext) compileShadowrocket() map[string]string {
	names := displayNames(ctx.Nodes, ctx.groupNames(shadowrocketPolicies), strings.NewReplacer(",", " ", "=", " ", "\r", " ", "\n", " ", "#", " ", ";", " ").Replace)
	var nodes, groups, rules, general []string
	for _, node := range ctx.Nodes {
		nodes = append(nodes, shadowrocketProxy(node, names[node.ID]))
	}
	for _, group := range ctx.Groups {
		fields := []string{groupStyles[group.Strategy]}
		for _, node := range ctx.members[group.ID] {
			fields = append(fields, names[node.ID])
		}
		if len(fields) > 1 {
			if group.Strategy != "select" {
				fields = append(fields, "url="+probeURL(group), "interval="+strconv.Itoa(group.IntervalSec))
			}
			groups = append(groups, group.ID+" = "+strings.Join(fields, ", "))
		}
	}
	for _, rule := range ctx.routes() {
		lines, err := ctx.shadowRules(rule, names)
		if err != nil {
			ctx.warn("rule-skipped", err.Error(), rule.ID)
			continue
		}
		rules = append(rules, lines...)
		if _, ok := negativeIPv4GeoIP(rule); ok {
			ctx.warn("rule-degraded", "Shadowrocket 将 IPv4 GeoIP 取反改为 GeoIP 直连和 IPv4 兜底两条规则", rule.ID)
		} else if rule.Action == "must_direct" {
			ctx.warn("rule-degraded", "Shadowrocket 将 must_direct 映射为直连", rule.ID)
		}
	}
	rules = append(rules, "FINAL,"+policy(ctx.fallback(), names, "DIRECT", "REJECT"))
	token := ctx.token
	if token == "" {
		token = "preview-token"
	}
	general = append(general, "update-url = "+ctx.baseURL+"/api/auth/subscribe/"+token+"/shadowrocket")
	dns, others := "system", []string{}
	upstreams := ctx.DNS.upstreams()
	if address := upstreams[Value(ctx.DNS.FallbackUpstream)]; address != "" {
		dns = shadowDNSAddress(address)
	} else if len(ctx.DNS.Upstreams) > 0 {
		dns = shadowDNSAddress(ctx.DNS.Upstreams[0].Address)
	}
	for _, item := range ctx.DNS.Upstreams {
		address := shadowDNSAddress(item.Address)
		if address != dns {
			others = append(others, address)
		}
	}
	for _, rule := range ctx.DNS.enabledRules() {
		if !ctx.DNS.DisableIPv6 || !aaaaReject(rule) {
			ctx.warn("dns-degraded", "Shadowrocket 使用默认与备用 DNS，上游分流规则已跳过", "")
			break
		}
	}
	general = append(general, "ipv6 = "+strconv.FormatBool(!ctx.DNS.DisableIPv6), "dns-server = "+dns)
	if len(others) > 0 {
		general = append(general, "fallback-dns-server = "+strings.Join(others, ", "))
	}
	return map[string]string{"general": strings.Join(general, "\n"), "nodes": strings.Join(nodes, "\n"),
		"groups": strings.Join(groups, "\n"), "rules": strings.Join(rules, "\n")}
}

func shadowDNSAddress(address string) string {
	if parsed, err := url.Parse(address); err == nil && parsed.Scheme == "udp" {
		if parsed.Port() == "" || parsed.Port() == "53" {
			return parsed.Hostname()
		}
		return parsed.Host
	}
	return address
}
