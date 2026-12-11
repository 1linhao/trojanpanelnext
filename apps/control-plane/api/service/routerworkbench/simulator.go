package routerworkbench

import (
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

func Simulate(d Draft, flow Flow, geo GeoIndex) Simulation {
	result := Simulation{Routing: RuleMatch{Action: d.Profile.RoutingFallback}}
	ip, _ := netip.ParseAddr(flow.Destination)
routes:
	for _, group := range orderedRoutes(d.Routing) {
		if group.Enabled {
			for _, rule := range group.Rules {
				if rule.Enabled && matchAll(rule.Conditions, flow, ip, geo) {
					result.Routing = RuleMatch{Action: rule.Action, GroupID: Ptr(group.ID), RuleID: Ptr(rule.ID)}
					break routes
				}
			}
		}
	}
	if flow.DNSQType == "" {
		return result
	}
	for _, group := range orderedDNS(d.DNS.Rules) {
		if group.Enabled {
			for _, rule := range group.Rules {
				if rule.Enabled && matchAll(rule.Conditions, flow, ip, geo) {
					result.DNS = &RuleMatch{Action: rule.Action, GroupID: Ptr(group.ID), RuleID: Ptr(rule.ID)}
					return result
				}
			}
		}
	}
	action := Value(d.DNS.FallbackUpstream)
	if action == "" {
		action = "as-is"
	}
	if d.DNS.DisableIPv6 && strings.EqualFold(flow.DNSQType, "aaaa") {
		action = "reject"
	}
	result.DNS = &RuleMatch{Action: action}
	return result
}

func matchAll(conditions []Condition, flow Flow, ip netip.Addr, geo GeoIndex) bool {
	for _, c := range conditions {
		yes, unknown := false, false
		for _, value := range conditionValues(c) {
			matched, known, valid := matches(c.Type, value, flow, ip, geo)
			if !valid {
				return false
			}
			yes = yes || matched
			unknown = unknown || !known
		}
		if (!c.Negate && !yes) || (c.Negate && (yes || unknown)) {
			return false
		}
	}
	return true
}

func domainMatch(kind, value, domain string) (bool, bool) {
	domain = strings.TrimRight(domain, ".")
	if kind == "DOMAIN-REGEX" {
		match, err := regexp.MatchString(value, domain)
		return match, err == nil
	}
	domain, value = strings.ToLower(domain), strings.ToLower(strings.TrimRight(value, "."))
	switch kind {
	case "DOMAIN":
		return domain == value, true
	case "DOMAIN-SUFFIX":
		return domain == value || strings.HasSuffix(domain, "."+value), true
	default:
		return strings.Contains(domain, value), true
	}
}

func matches(kind, value string, flow Flow, ip netip.Addr, geo GeoIndex) (matched, known, valid bool) {
	if matcher := domainMatchers[kind]; matcher != "" {
		if flow.Domain == "" {
			return false, false, true
		}
		matched, valid := domainMatch(matcher, value, flow.Domain)
		return matched, true, valid
	}
	switch kind {
	case "geosite":
		domains, ok := geo.GeoSite[strings.ToLower(value)]
		if !ok || flow.Domain == "" {
			return false, false, true
		}
		for _, d := range domains {
			if match, valid := domainMatch(d.Kind, d.Value, flow.Domain); match || !valid {
				return match, true, valid
			}
		}
		return false, true, true
	case "geoip":
		entry, ok := geo.GeoIP[strings.ToLower(value)]
		if !ok || !ip.IsValid() {
			return false, false, true
		}
		for _, prefix := range entry.Networks {
			if prefix.Contains(ip) {
				return !entry.Inverse, true, true
			}
		}
		return entry.Inverse, true, true
	case "ip_cidr":
		if !ip.IsValid() {
			return false, false, true
		}
		prefix, err := network(value)
		return prefix.Contains(ip), true, err == nil
	case "ip_version":
		version := flow.IPVersion
		if version == 0 && ip.IsValid() {
			version = 6
			if ip.Is4() {
				version = 4
			}
		}
		return strconv.Itoa(version) == value, version != 0, true
	case "dst_port":
		if flow.Port == 0 {
			return false, false, true
		}
		start, end, span := strings.Cut(value, "-")
		lo, err := strconv.Atoi(start)
		hi := lo
		if err != nil {
			return false, true, false
		}
		if span {
			hi, err = strconv.Atoi(end)
		}
		return lo <= flow.Port && flow.Port <= hi, true, err == nil
	case "l4_proto":
		return flow.Protocol != "" && strings.EqualFold(flow.Protocol, value), flow.Protocol != "", true
	case "process_name":
		return flow.ProcessName == value, flow.ProcessName != "", true
	case "qtype":
		return flow.DNSQType != "" && strings.EqualFold(flow.DNSQType, value), flow.DNSQType != "", true
	}
	return false, false, false
}
