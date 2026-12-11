package routerworkbench

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

var xrayDomainPrefix = map[string]string{
	"domain_full": "full:", "domain_suffix": "domain:", "domain_keyword": "keyword:", "domain_regex": "regexp:", "geosite": "geosite:",
}

func nodeTag(id string) string { return "node:" + id + ":" }

func xrayStream(node Node) map[string]any {
	p := node.Params
	if stream, ok := p["streamSettings"].(map[string]any); ok {
		return copyFields(stream)
	}
	defaultSecurity := "none"
	if node.Protocol == "trojan" || node.Protocol == "hysteria2" {
		defaultSecurity = "tls"
	}
	network := param(p, "type", param(p, "network", "tcp"))
	security := param(p, "security", defaultSecurity)
	stream := map[string]any{"network": network, "security": security}
	switch security {
	case "tls":
		tls := map[string]any{"serverName": param(p, "sni", node.Server)}
		if alpn := listParam(p["alpn"]); alpn != "" {
			tls["alpn"] = strings.Split(alpn, ",")
		}
		if fp := param(p, "fp", param(p, "client-fingerprint", "")); fp != "" {
			tls["fingerprint"] = fp
		}
		if v := option(p, "allowInsecure", p["skip-cert-verify"]); v != nil {
			tls["allowInsecure"] = v
		}
		stream["tlsSettings"] = tls
	case "reality":
		reality := map[string]any{"serverName": param(p, "sni", node.Server), "fingerprint": param(p, "fp", "chrome"),
			"publicKey": param(p, "pbk", ""), "shortId": param(p, "sid", "")}
		if spider := param(p, "spx", ""); spider != "" {
			reality["spiderX"] = spider
		}
		stream["realitySettings"] = reality
	}
	switch network {
	case "ws":
		stream["wsSettings"] = map[string]any{"path": param(p, "path", "/"), "host": param(p, "host", node.Server)}
	case "grpc":
		stream["grpcSettings"] = map[string]any{"serviceName": param(p, "serviceName", "")}
	}
	return stream
}

func xrayHysteriaStream(node Node) map[string]any {
	p := node.Params
	stream := xrayStream(node)
	stream["network"] = "hysteria"
	stream["hysteriaSettings"] = map[string]any{"version": 2, "auth": param(p, "password", "")}
	quic := map[string]any{}
	for k, key := range map[string]string{"up": "brutalUp", "down": "brutalDown"} {
		if value := param(p, k, ""); value != "" && value != "0" {
			switch p[k].(type) {
			case int, float64, uint:
				value += " mbps"
			}
			quic[key] = value
		}
	}
	if ports := param(p, "ports", ""); ports != "" {
		quic["udpHop"] = map[string]any{"ports": ports, "interval": option(p, "hop-interval", 30)}
	}
	mask, _ := stream["finalmask"].(map[string]any)
	mask = copyFields(mask)
	if len(quic) > 0 {
		if existing, ok := mask["quicParams"].(map[string]any); ok {
			for key, value := range existing {
				quic[key] = value
			}
		}
		mask["quicParams"] = quic
	}
	if obfs := param(p, "obfs-password", ""); obfs != "" {
		mask["udp"] = []any{map[string]any{"type": "salamander", "settings": map[string]any{"password": obfs}}}
	}
	if len(mask) > 0 {
		stream["finalmask"] = mask
	}
	return stream
}

func xrayOutbound(node Node) map[string]any {
	p := node.Params
	protocol := node.Protocol
	endpoint := map[string]any{"address": node.Server, "port": node.Port}
	result := map[string]any{"tag": nodeTag(node.ID)}
	if protocol != "wireguard" {
		result["streamSettings"] = xrayStream(node)
	}
	var settings any
	switch protocol {
	case "vless", "vmess":
		user := map[string]any{"id": param(p, "uuid", "")}
		if protocol == "vless" {
			user["encryption"], user["flow"] = param(p, "encryption", "none"), param(p, "flow", "")
		} else {
			user["alterId"], user["security"] = option(p, "alterId", 0), param(p, "cipher", "auto")
		}
		endpoint["users"] = []any{user}
		settings = map[string]any{"vnext": []any{endpoint}}
	case "hysteria2":
		protocol = "hysteria"
		endpoint["version"] = 2
		settings = endpoint
		result["streamSettings"] = xrayHysteriaStream(node)
	case "wireguard":
		settings = option(p, "settings", p)
	default:
		switch protocol {
		case "ss":
			protocol = "shadowsocks"
			endpoint["method"], endpoint["password"] = param(p, "method", param(p, "cipher", "")), param(p, "password", "")
		case "trojan":
			endpoint["password"] = param(p, "password", "")
		case "socks5", "http":
			if protocol == "socks5" {
				protocol = "socks"
			}
			if p["username"] != nil {
				endpoint["users"] = []any{map[string]any{"user": p["username"], "pass": param(p, "password", "")}}
			}
		}
		settings = map[string]any{"servers": []any{endpoint}}
	}
	result["protocol"], result["settings"] = protocol, settings
	return result
}

type xrayRoute struct {
	fields       map[string]any
	action, note string
}

func xrayCriteria(rule Rule) ([]xrayRoute, error) {
	note := rule.Note
	if note == "" {
		note = rule.ID
	}
	if c, ok := negativeIPv4GeoIP(rule); ok {
		tags := conditionValues(c)
		for i := range tags {
			tags[i] = "geoip:" + tags[i]
		}
		return []xrayRoute{
			{map[string]any{"ip": tags}, "direct", note},
			{map[string]any{"ip": []string{"0.0.0.0/0"}}, rule.Action, note},
		}, nil
	}
	fields := map[string]any{}
	for _, c := range rule.Conditions {
		if c.Negate || c.Type == "process_name" {
			return nil, fmt.Errorf("Xray 跳过不兼容的进程或取反条件")
		}
		values := conditionValues(c)
		field := "domain"
		var value any = values
		switch c.Type {
		case "geoip", "ip_version", "ip_cidr":
			field = "ip"
			for i, part := range values {
				switch c.Type {
				case "geoip":
					values[i] = "geoip:" + part
				case "ip_version":
					address, err := ipFamily(part)
					if err != nil {
						return nil, err
					}
					values[i] = address
				case "ip_cidr":
					address, err := network(part)
					if err != nil {
						return nil, err
					}
					values[i] = address.String()
				}
			}
		case "l4_proto":
			field, value = "network", strings.Join(values, ",")
		case "dst_port":
			field, value = "port", strings.Join(values, ",")
		default:
			for i := range values {
				values[i] = xrayDomainPrefix[c.Type] + values[i]
			}
		}
		if _, exists := fields[field]; exists {
			return nil, fmt.Errorf("Xray 跳过同类条件的逻辑与")
		}
		fields[field] = value
	}
	return []xrayRoute{{fields, rule.Action, note}}, nil
}

func (ctx *renderContext) xrayDNS() map[string]any {
	config := ctx.DNS
	upstreams := config.upstreams()
	servers := []any{}
	for _, rule := range config.enabledRules() {
		if len(rule.Conditions) == 1 {
			c := rule.Conditions[0]
			if prefix := xrayDomainPrefix[c.Type]; prefix != "" && !c.Negate && upstreams[rule.Action] != "" {
				domains := conditionValues(c)
				for i := range domains {
					domains[i] = prefix + domains[i]
				}
				servers = append(servers, map[string]any{"address": upstreams[rule.Action], "skipFallback": true, "domains": domains})
				continue
			}
			if config.DisableIPv6 && aaaaReject(rule) {
				continue
			}
		}
		ctx.warn("dns-degraded", "Xray 跳过无法映射的 DNS 规则 "+rule.ID, rule.ID)
	}
	if address := upstreams[Value(config.FallbackUpstream)]; address != "" {
		servers = append(servers, address)
	} else {
		for _, upstream := range config.Upstreams {
			servers = append(servers, upstream.Address)
		}
	}
	strategy := "UseIP"
	if config.DisableIPv6 {
		strategy = "UseIPv4"
	}
	return map[string]any{"queryStrategy": strategy, "servers": servers}
}

func xrayAction(action string, targets map[string]map[string]any) map[string]any {
	switch action {
	case "direct", "must_direct":
		return map[string]any{"outboundTag": "direct"}
	case "block":
		return map[string]any{"outboundTag": "block"}
	}
	kind, id, _ := strings.Cut(action, ":")
	if kind == "group" {
		if target := targets[id]; target != nil {
			return target
		}
		return map[string]any{"balancerTag": id}
	}
	return map[string]any{"outboundTag": nodeTag(id)}
}

func (ctx *renderContext) compileXray() (string, []map[string]any, error) {
	names := displayNames(ctx.Nodes, stringSet([]string{"自动智能分流"}), strings.TrimSpace)
	if ctx.target == "v2ray-links" {
		links := []string{}
		for _, node := range ctx.Nodes {
			if link := nodeURI(node, names[node.ID]); link != "" && node.Protocol != "http" {
				links = append(links, link)
			} else {
				ctx.warn("link-skipped", fmt.Sprintf("裸节点订阅跳过 %s 的 %s 协议", node.ID, node.Protocol), "")
			}
		}
		return base64.StdEncoding.EncodeToString([]byte(strings.Join(links, "\n"))), nil, nil
	}
	rules := []xrayRoute{}
	for _, rule := range ctx.routes() {
		translated, err := xrayCriteria(rule)
		if err != nil {
			ctx.warn("rule-skipped", err.Error(), rule.ID)
			continue
		}
		rules = append(rules, translated...)
		if _, ok := negativeIPv4GeoIP(rule); ok {
			ctx.warn("rule-degraded", "Xray 将 IPv4 GeoIP 取反改为 GeoIP 直连和 IPv4 兜底两条规则", rule.ID)
		} else if rule.Action == "must_direct" {
			ctx.warn("rule-degraded", "Xray 将 must_direct 映射为直连", rule.ID)
		}
	}
	rules = append(rules, xrayRoute{map[string]any{"network": "tcp,udp"}, ctx.fallback(), "默认路由"})
	if ctx.target == "v2ray-rules" {
		data := make([]map[string]any, 0, len(rules))
		degraded := false
		for _, rule := range rules {
			fields := rule.fields
			target := xrayAction(rule.action, nil)
			outbound, _ := target["outboundTag"].(string)
			if outbound != "direct" && outbound != "block" {
				outbound, degraded = "proxy", true
			}
			fields["outboundTag"], fields["enabled"], fields["remarks"] = outbound, true, rule.note
			data = append(data, fields)
		}
		if degraded {
			ctx.warn("rules-degraded", "独立规则集的节点或代理组动作使用客户端的 proxy", "")
		}
		output, err := json.MarshalIndent(data, "", "  ")
		return string(output), nil, err
	}
	dns := ctx.xrayDNS()
	outbounds := []map[string]any{{"tag": "direct", "protocol": "freedom"}, {"tag": "block", "protocol": "blackhole"}}
	for _, node := range ctx.Nodes {
		outbounds = append(outbounds, xrayOutbound(node))
	}
	balancers, targets := []map[string]any{}, map[string]map[string]any{}
	probe := map[string]any{"destination": ProbeURL, "interval": "300s", "sampling": 1}
	probeSet := false
	for _, group := range ctx.Groups {
		if group.Strategy == "url_test" && !probeSet {
			probe["destination"], probe["interval"] = probeURL(group), fmt.Sprintf("%ds", group.IntervalSec)
			probeSet = true
		}
		members := ctx.members[group.ID]
		if len(members) == 0 {
			continue
		}
		tags := make([]string, 0, len(members))
		for _, node := range members {
			tags = append(tags, nodeTag(node.ID))
		}
		if group.Strategy == "select" {
			targets[group.ID] = map[string]any{"outboundTag": tags[0]}
			ctx.warn("group-degraded", "Xray 自动配置的手动组 "+group.ID+" 固定首个节点", "")
			continue
		}
		strategy := "leastPing"
		if group.Strategy == "load_balance" {
			strategy = "roundRobin"
		}
		if group.Strategy == "fallback" {
			ctx.warn("group-degraded", "Xray 将代理组 "+group.ID+" 的故障转移映射为延迟优选", "")
		}
		balancers = append(balancers, map[string]any{"tag": group.ID, "selector": tags, "strategy": map[string]any{"type": strategy}, "fallbackTag": tags[0]})
		targets[group.ID] = map[string]any{"balancerTag": group.ID}
	}
	selectors := make([]string, 0, len(ctx.Nodes))
	for _, node := range ctx.Nodes {
		selectors = append(selectors, nodeTag(node.ID))
	}
	makeConfig := func(remark, fixed string) map[string]any {
		entries := make([]map[string]any, 0, len(rules))
		for i, rule := range rules {
			entry := copyFields(rule.fields)
			entry["type"] = "field"
			if fixed != "" && (rule.action == "group:default" || (i == len(rules)-1 && strings.HasPrefix(rule.action, "group:"))) {
				entry["outboundTag"] = nodeTag(fixed)
			} else {
				for key, value := range xrayAction(rule.action, targets) {
					entry[key] = value
				}
			}
			entries = append(entries, entry)
		}
		selected := make([]map[string]any, 0, len(balancers))
		for _, item := range balancers {
			if fixed == "" || item["tag"] != "default" {
				selected = append(selected, item)
			}
		}
		config := map[string]any{"remarks": remark, "dns": dns, "outbounds": outbounds,
			"routing": map[string]any{"domainStrategy": "IPIfNonMatch", "rules": entries, "balancers": selected}}
		if len(selected) > 0 {
			config["burstObservatory"] = map[string]any{"subjectSelector": selectors, "pingConfig": probe}
		}
		return config
	}
	configs := []map[string]any{makeConfig("自动智能分流", "")}
	for _, node := range ctx.Nodes {
		configs = append(configs, makeConfig(names[node.ID], node.ID))
	}
	return "", configs, nil
}

func copyFields(source map[string]any) map[string]any {
	cloned := make(map[string]any, len(source))
	for key, val := range source {
		cloned[key] = val
	}
	return cloned
}

func renderXrayTemplate(template string, configs []map[string]any) (string, error) {
	var base map[string]json.RawMessage
	if err := json.Unmarshal([]byte(DefaultTemplates()["xray"]), &base); err != nil {
		return "", err
	}
	bodyTemplate := false
	for _, match := range variable.FindAllStringSubmatch(template, -1) {
		bodyTemplate = bodyTemplate || match[1] == "body"
	}
	if !bodyTemplate {
		var overrides map[string]json.RawMessage
		if err := json.Unmarshal([]byte(template), &overrides); err != nil {
			return "", err
		}
		if overrides == nil {
			return "", fmt.Errorf("Xray 底座应为 JSON 对象")
		}
		for _, key := range []string{"log", "inbounds"} {
			if value, ok := overrides[key]; ok {
				base[key] = value
			}
		}
	}
	for _, config := range configs {
		for key, value := range base {
			config[key] = value
		}
	}
	body, err := json.MarshalIndent(configs, "", "  ")
	if err != nil {
		return "", err
	}
	if bodyTemplate {
		return substitute(template, map[string]string{"body": string(body)})
	}
	return string(body), nil
}
