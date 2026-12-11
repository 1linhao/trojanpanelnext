package routerworkbench

import (
	"fmt"
	"sort"
	"strings"
)

var daePolicies = []string{"direct", "must_direct", "block", "must_rules"}
var daeStrategies = map[string]string{"select": "fixed(0)", "url_test": "min_moving_avg", "fallback": "min_moving_avg", "load_balance": "random"}

type daeMatcher struct{ function, prefix string }

var daeMatchers = map[string]daeMatcher{
	"domain_full": {"domain", ""}, "domain_suffix": {"domain", "suffix:"}, "domain_keyword": {"domain", "keyword:"},
	"domain_regex": {"domain", "regex:"}, "geosite": {"domain", "geosite:"}, "ip_cidr": {"dip", ""},
	"geoip": {"dip", "geoip:"}, "ip_version": {"ipversion", ""}, "l4_proto": {"l4proto", ""},
	"dst_port": {"dport", ""}, "process_name": {"pname", ""}, "qtype": {"qtype", ""},
}

func daeQuote(text string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, "'", `\'`, "\n", `\n`).Replace(text) + "'"
}

func daeName(name string) string {
	if strings.Contains(name, "'") {
		return "\"" + name + "\""
	}
	return "'" + name + "'"
}

func daeConditions(conditions []Condition, dns bool) string {
	terms := make([]string, 0, len(conditions))
	for _, c := range conditions {
		matcher := daeMatchers[c.Type]
		if dns && matcher.function == "domain" {
			matcher.function = "qname"
		}
		values := conditionValues(c)
		for i := range values {
			values[i] = matcher.prefix + daeQuote(values[i])
		}
		term := matcher.function + "(" + strings.Join(values, ", ") + ")"
		if c.Negate {
			term = "!" + term
		}
		terms = append(terms, term)
	}
	return strings.Join(terms, " && ")
}

func (ctx *renderContext) compileDAE() map[string]string {
	used := ctx.groupNames(daePolicies)
	names := displayNames(ctx.Nodes, ctx.groupNames(daePolicies), func(name string) string {
		name = strings.NewReplacer("\r", " ", "\n", " ").Replace(name)
		if strings.Contains(name, "'") && strings.Contains(name, "\"") {
			name = strings.ReplaceAll(name, "'", "’")
		}
		return name
	})
	var nodes, groups, upstreams, dnsRules, routes []string
	for _, node := range ctx.Nodes {
		nodes = append(nodes, "  "+daeQuote(nodeURI(node, names[node.ID])))
	}
	for _, group := range ctx.Groups {
		var members []string
		for _, node := range ctx.members[group.ID] {
			members = append(members, daeName(names[node.ID]))
		}
		if len(members) > 0 {
			groups = append(groups, daeGroup(group.ID, members, daeStrategies[group.Strategy]))
			if group.Strategy == "fallback" {
				ctx.warn("group-degraded", "dae 将代理组 "+group.ID+" 的故障转移映射为延迟优选", "")
			}
		}
	}
	targets := map[string]string{}
	nodeIDs := map[string]bool{}
	actions := []string{ctx.fallback()}
	for _, rule := range ctx.routes() {
		actions = append(actions, rule.Action)
	}
	for _, action := range actions {
		if id, ok := nodeAction(action); ok && names[id] != "" {
			nodeIDs[id] = true
		}
	}
	ids := make([]string, 0, len(nodeIDs))
	for id := range nodeIDs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		target := "node-" + id
		for used[target] {
			target = "node-" + target
		}
		targets[id], used[target] = target, true
		groups = append(groups, daeGroup(target, []string{daeName(names[id])}, "fixed(0)"))
	}
	actionName := func(action string) string {
		if action == "must_direct" {
			return action
		}
		return policy(action, targets, "direct", "block")
	}
	for _, u := range ctx.DNS.Upstreams {
		upstreams = append(upstreams, "    "+u.ID+": "+daeQuote(u.Address))
	}
	rejectsAAAA := false
	for _, g := range orderedDNS(ctx.DNS.Rules) {
		dnsRules = append(dnsRules, fmt.Sprintf("      # [%d] %s", g.Priority, daeComment(g.Name)))
		for _, r := range g.Rules {
			indent := "      "
			if !g.Enabled || !r.Enabled {
				indent += "# "
			} else if aaaaReject(r) {
				rejectsAAAA = true
			}
			dnsRules = append(dnsRules, indent+daeConditions(r.Conditions, true)+" -> "+r.Action)
		}
	}
	if ctx.DNS.DisableIPv6 && !rejectsAAAA {
		dnsRules = append([]string{"      qtype(aaaa) -> reject"}, dnsRules...)
	}
	defaultDNS := Value(ctx.DNS.FallbackUpstream)
	if defaultDNS == "" {
		defaultDNS = "as-is"
	}
	dnsRules = append(dnsRules, "      fallback: "+defaultDNS)
	for _, g := range ctx.Routing {
		routes = append(routes, fmt.Sprintf("  # [%d] %s", g.Priority, daeComment(g.Name)))
		for _, r := range g.Rules {
			indent := "  "
			if !g.Enabled || !r.Enabled {
				indent += "# "
			}
			routes = append(routes, indent+daeConditions(r.Conditions, false)+" -> "+actionName(r.Action))
		}
	}
	routes = append(routes, "  fallback: "+actionName(ctx.fallback()))
	return map[string]string{
		"nodes": strings.Join(nodes, "\n"), "groups": strings.Join(groups, "\n"), "upstreams": strings.Join(upstreams, "\n"),
		"dns_rules": strings.Join(dnsRules, "\n"), "routing": strings.Join(routes, "\n"),
	}
}

func daeComment(s string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
}

func daeGroup(id string, members []string, strategy string) string {
	return fmt.Sprintf("  %s {\n    filter: name(%s)\n    policy: %s\n  }", id, strings.Join(members, ", "), strategy)
}
