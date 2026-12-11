package api

import (
	"net/http/httptest"
	"testing"
	"trojan-panel/service"
)

func TestSubscriptionTargetResolution(t *testing.T) {
	for _, tc := range []struct {
		path, query, client, template, agent, target, platform string
	}{
		{"dae", "clash", "xray", "links", "Shadowrocket", "dae", "ios"},
		{"", "v2ray-rules", "clash", "default", "v2rayNG Android", "v2ray-rules", "android"},
		{"", "", "v2ray", "links", "v2rayN Windows", "v2ray-links", "windows"},
		{"", "", "xray", "full", "", "xray", "linux"},
		{"", "", "clash-meta", "default", "", "clash", "linux"},
		{"", "", "auto", "", "Shadowrocket iPhone", "shadowrocket", "ios"},
		{"", "", "", "", "unknown", "clash", "linux"},
	} {
		target, ok := service.SubscriptionTarget(tc.path, tc.query, tc.client, tc.template, tc.agent)
		if !ok || target != tc.target || service.SubscriptionPlatform(tc.agent, target) != tc.platform {
			t.Fatalf("selection %+v returned %q, %t", tc, target, ok)
		}
	}
	if got := buildSubscribePath("token", "auto", "default"); got != "/api/auth/subscribe/dG9rZW4" {
		t.Fatal(got)
	}
	if got := buildSubscribePath("token", "xray", "v2ray-links"); got != "/api/auth/subscribe/dG9rZW4/v2ray-links" {
		t.Fatal(got)
	}
}

func TestSubscriptionQRCodeURL(t *testing.T) {
	tests := []struct {
		name      string
		request   string
		peer      string
		proto     string
		forwarded string
		want      string
	}{
		{"bundled reverse proxy", "http://127.0.0.1:8081/", "127.0.0.1:12345", "https", "panel.example.com", "https://panel.example.com"},
		{"forwarded public port", "http://localhost:8081/", "[::1]:12345", "https", "panel.example.com:8443", "https://panel.example.com:8443"},
		{"direct HTTPS", "https://panel.example.com/", "192.0.2.1:12345", "", "", "https://panel.example.com"},
		{"original host already preserved", "http://panel.example.com/", "127.0.0.1:12345", "https", "foreign.example", "https://panel.example.com"},
		{"ignore forwarded host from nonlocal peer", "http://127.0.0.1:8081/", "192.0.2.1:12345", "", "foreign.example", "http://127.0.0.1:8081"},
		{"ignore malformed forwarded authority", "http://127.0.0.1:8081/", "127.0.0.1:12345", "https", "panel.example.com, foreign.example", "https://127.0.0.1:8081"},
	}
	path := buildSubscribePath("test-token", "xray", "default")
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tc.request, nil)
			req.RemoteAddr = tc.peer
			req.Header.Set("X-Forwarded-Proto", tc.proto)
			req.Header.Set("X-Forwarded-Host", tc.forwarded)
			if got := subscriptionQRCodeURL(req, path); got != tc.want+path {
				t.Fatalf("got %q, want %q", got, tc.want+path)
			}
		})
	}
}
