package routerworkbench

import (
	"strings"
	"testing"
)

func TestWorkbenchCompilersAndSimulation(t *testing.T) {
	imported := ParseDAE(`
node {
  remote: 'trojan://fixture@192.0.2.1:443'
}
group {
  default {
    filter: name(remote)
    policy: min_moving_avg
  }
}
dns {
  upstream {
    primary: 'tcp://192.0.2.53:53'
  }
  routing {
    request {
      qname(suffix:example.org) -> primary
      fallback: as-is
    }
  }
}
routing {
  # [10] Demo
  domain(suffix:example.org) -> block
  fallback: default
}
`, "default", "Demo")
	if len(imported.Warnings) != 0 || len(imported.Draft.Nodes) != 1 {
		t.Fatalf("unexpected import: %+v", imported)
	}
	draft := imported.Draft
	for target, fragment := range map[string]string{
		"clash": "DOMAIN-SUFFIX,example.org,REJECT", "xray": `"domain:example.org"`, "dae": "-> block",
		"shadowrocket": "FINAL,default", "v2ray-rules": `"outboundTag": "proxy"`, "v2ray-links": "dHJvamFuOi8v",
	} {
		result := Render(draft, draft.Nodes, nil, target, "", "https://panel.example", "fixture")
		if !result.Valid || !strings.Contains(result.Content, fragment) {
			t.Fatalf("%s: %v\n%s", target, result.ValidationErrors, result.Content)
		}
	}
	flow := Simulate(draft, Flow{Domain: "www.example.org", DNSQType: "A"}, GeoIndex{})
	if flow.Routing.Action != "block" || flow.Routing.RuleID == nil || flow.DNS == nil || flow.DNS.Action != "primary" {
		t.Fatalf("unexpected simulation: %+v", flow)
	}
	draft.Templates = []TemplateOverride{{ClientType: "clash", TemplateContent: "invalid: [\n", Enabled: true}}
	result := Render(draft, draft.Nodes, nil, "clash", "linux", "", "")
	if result.Valid || len(result.ValidationDiagnostics) != 1 || result.ValidationDiagnostics[0].Location == nil {
		t.Fatalf("malformed override accepted: %+v", result)
	}
}
