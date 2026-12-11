package routerworkbench

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var clashPolicies = []string{"DIRECT", "REJECT", "REJECT-DROP", "PASS", "COMPATIBLE", "GLOBAL"}
var groupStyles = map[string]string{"url_test": "url-test", "select": "select", "fallback": "fallback", "load_balance": "load-balance"}
var domainMatchers = map[string]string{
	"domain_full": "DOMAIN", "domain_suffix": "DOMAIN-SUFFIX", "domain_keyword": "DOMAIN-KEYWORD", "domain_regex": "DOMAIN-REGEX",
}
var clashMatchers = map[string]string{
	"geosite": "GEOSITE", "geoip": "GEOIP", "l4_proto": "NETWORK", "dst_port": "DST-PORT", "process_name": "PROCESS-NAME",
}
var androidPackage = regexp.MustCompile(`^[A-Za-z_][\w]*(\.[A-Za-z_][\w]*)+$`)

func probeURL(group ProxyGroup) string {
	if url := Value(group.TestURL); url != "" {
		return url
	}
	return ProbeURL
}

func ipRule(value string) (string, error) {
	prefix, err := network(value)
	if err != nil {
		return "", err
	}
	kind := "IP-CIDR"
	if prefix.Addr().Is6() {
		kind = "IP-CIDR6"
	}
	return kind + "," + prefix.String(), nil
}

func clashTerm(c Condition, platform string) (string, error) {
	values := conditionValues(c)
	if c.Type == "dst_port" {
		values = []string{strings.Join(values, "/")}
	}
	leaves := make([]string, 0, len(values))
	for _, value := range values {
		switch c.Type {
		case "ip_version", "ip_cidr":
			if c.Type == "ip_version" {
				var err error
				value, err = ipFamily(value)
				if err != nil {
					return "", err
				}
			}
			leaf, err := ipRule(value)
			if err != nil {
				return "", err
			}
			leaves = append(leaves, leaf+",no-resolve")
		default:
			if c.Type == "process_name" && platform == "android" && !androidPackage.MatchString(value) {
				return "", fmt.Errorf("Android 进程条件需要应用包名")
			}
			kind := domainMatchers[c.Type]
			if kind == "" {
				kind = clashMatchers[c.Type]
			}
			leaves = append(leaves, kind+","+value)
		}
	}
	expression := leaves[0]
	if len(leaves) > 1 {
		expression = "OR,((" + strings.Join(leaves, "),(") + "))"
	}
	if c.Negate {
		expression = "NOT,((" + expression + "))"
	}
	return expression, nil
}

func clashProxy(node Node, name string) map[string]any {
	params := map[string]any{}
	for k, v := range node.Params {
		params[k] = v
	}
	if node.Protocol == "ss" && params["method"] != nil {
		params["cipher"] = params["method"]
		delete(params, "method")
	}
	if (node.Protocol == "vless" || node.Protocol == "vmess") && params["sni"] != nil {
		params["servername"] = params["sni"]
		delete(params, "sni")
	}
	if v := params["type"]; v != nil && params["network"] == nil {
		params["network"] = v
	}
	if security := param(params, "security", ""); security != "" {
		if node.Protocol != "hysteria2" {
			params["tls"] = security == "tls" || security == "reality"
		}
		if security == "reality" {
			params["reality-opts"] = map[string]any{"public-key": params["pbk"], "short-id": params["sid"]}
		}
	}
	if params["fp"] != nil && params["client-fingerprint"] == nil {
		params["client-fingerprint"] = params["fp"]
	}
	if params["allowInsecure"] != nil {
		params["skip-cert-verify"] = params["allowInsecure"]
	}
	if params["network"] == "ws" && params["ws-opts"] == nil {
		params["ws-opts"] = map[string]any{"path": param(params, "path", "/"), "headers": map[string]any{"Host": param(params, "host", node.Server)}}
	}
	if params["network"] == "grpc" && params["grpc-opts"] == nil {
		params["grpc-opts"] = map[string]any{"grpc-service-name": param(params, "serviceName", "")}
	}
	if node.Protocol == "vmess" && params["alterId"] == nil {
		params["alterId"] = 0
	}
	if node.Protocol == "vmess" && params["cipher"] == nil {
		params["cipher"] = "auto"
	}
	if node.Protocol == "hysteria2" {
		delete(params, "network")
	}
	for _, key := range []string{"streamSettings", "security", "pbk", "sid", "spx", "fp", "path", "host", "serviceName", "allowInsecure", "packetEncoding"} {
		delete(params, key)
	}
	params["name"], params["type"], params["server"], params["port"] = name, node.Protocol, node.Server, node.Port
	return params
}

func (ctx *renderContext) compileClash() (map[string]string, error) {
	names := displayNames(ctx.Nodes, ctx.groupNames(clashPolicies), strings.NewReplacer(",", " ", "\r", " ", "\n", " ").Replace)
	proxies, groups := []map[string]any{}, []map[string]any{}
	for _, node := range ctx.Nodes {
		proxies = append(proxies, clashProxy(node, names[node.ID]))
	}
	for _, group := range ctx.Groups {
		members := ctx.members[group.ID]
		if len(members) == 0 {
			continue
		}
		selected := make([]string, 0, len(members))
		for _, node := range members {
			selected = append(selected, names[node.ID])
		}
		item := map[string]any{"name": group.ID, "type": groupStyles[group.Strategy], "proxies": selected}
		if group.Strategy != "select" {
			item["url"], item["interval"] = probeURL(group), group.IntervalSec
		}
		groups = append(groups, item)
	}
	body := map[string]any{"proxies": proxies, "proxy-groups": groups, "dns": ctx.clashDNS()}
	if source := ctx.geo; source != nil {
		urls := map[string]string{}
		for kind, url := range map[string]*string{"geosite": source.GeoSiteURL, "geoip": source.GeoIPURL, "mmdb": source.MMDBURL} {
			if Value(url) != "" {
				urls[kind] = *url
			}
		}
		if len(urls) > 0 {
			body["geox-url"], body["geo-auto-update"] = urls, true
			if urls["geoip"] != "" {
				body["geodata-mode"] = true
			}
		}
	}
	rules := []string{}
	for _, rule := range ctx.routes() {
		terms := []string{}
		for _, c := range rule.Conditions {
			term, err := clashTerm(c, ctx.platform)
			if err != nil {
				ctx.warn("rule-skipped", err.Error(), rule.ID)
				break
			}
			terms = append(terms, term)
		}
		if len(terms) != len(rule.Conditions) {
			continue
		}
		action := policy(rule.Action, names, "DIRECT", "REJECT")
		if len(terms) == 1 {
			term := strings.TrimSuffix(terms[0], ",no-resolve")
			rules = append(rules, term+","+action+strings.TrimPrefix(terms[0], term))
		} else {
			rules = append(rules, "AND,(("+strings.Join(terms, "),(")+")),"+action)
		}
	}
	body["rules"] = append(rules, "MATCH,"+policy(ctx.fallback(), names, "DIRECT", "REJECT"))
	data, err := yaml.Marshal(body)
	return map[string]string{"body": string(data)}, err
}

func (ctx *renderContext) clashDNS() map[string]any {
	config := ctx.DNS
	upstreams := config.upstreams()
	dns := map[string]any{"enable": len(upstreams) > 0, "ipv6": !config.DisableIPv6}
	if len(upstreams) > 0 {
		servers := []string{}
		if address := upstreams[Value(config.FallbackUpstream)]; address != "" {
			servers = append(servers, address)
		} else {
			for _, upstream := range config.Upstreams {
				servers = append(servers, upstream.Address)
			}
		}
		dns["nameserver"] = servers
	}
	prefixes := map[string]string{"domain_full": "", "domain_suffix": "+.", "geosite": "geosite:"}
	policies := map[string]string{}
	for _, rule := range config.enabledRules() {
		if len(rule.Conditions) == 1 {
			c := rule.Conditions[0]
			prefix, ok := prefixes[c.Type]
			if ok && !c.Negate && upstreams[rule.Action] != "" {
				for _, value := range conditionValues(c) {
					if _, exists := policies[prefix+value]; !exists {
						policies[prefix+value] = upstreams[rule.Action]
					}
				}
				continue
			}
			if config.DisableIPv6 && aaaaReject(rule) {
				continue
			}
		}
		ctx.warn("dns-degraded", "Mihomo 跳过无法映射的 DNS 规则 "+rule.ID, rule.ID)
	}
	if len(policies) > 0 {
		dns["nameserver-policy"] = policies
	}
	return dns
}
