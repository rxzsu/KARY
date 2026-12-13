package core

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const sampleLinks = `vless://11111111-2222-3333-4444-555555555555@example.com:443?security=reality&sni=cdn.example.com&fp=chrome&pbk=jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0&sid=01&flow=xtls-rprx-vision&type=tcp#%D0%A1%D1%82%D0%BE%D0%BA%D0%B3%D0%BE%D0%BB%D1%8C%D0%BC
trojan://secret@trojan.example.com:8443?sni=trojan.example.com&type=ws&path=%2Fws#%D0%A4%D1%80%D0%B0%D0%BD%D0%BA%D1%84%D1%83%D1%80%D1%82
ss://YWVzLTI1Ni1nY206cGFzc3dvcmQ=@ss.example.com:8388#SS
vmess://eyJ2IjoiMiIsInBzIjoiVk1lc3MiLCJhZGQiOiJ2bS5leGFtcGxlLmNvbSIsInBvcnQiOiI0NDMiLCJpZCI6IjExMTExMTExLTIyMjItMzMzMy00NDQ0LTU1NTU1NTU1NTU1NSIsImFpZCI6IjAiLCJzY3kiOiJhdXRvIiwibmV0Ijoid3MiLCJob3N0Ijoidm0uZXhhbXBsZS5jb20iLCJwYXRoIjoiL3BhdGgiLCJ0bHMiOiJ0bHMifQ==
`

func TestParseLinks(t *testing.T) {
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(nodes) != 4 {
		t.Fatalf("expected 4 nodes, got %d", len(nodes))
	}
	wantTypes := []string{"vless", "trojan", "shadowsocks", "vmess"}
	for i, n := range nodes {
		if n.Type != wantTypes[i] {
			t.Errorf("node %d: type %s, want %s", i, n.Type, wantTypes[i])
		}
		if n.Tag == "" {
			t.Errorf("node %d: empty tag", i)
		}
	}

	vless := nodes[0]
	if vless.Name != "Стокгольм" {
		t.Errorf("vless name = %q", vless.Name)
	}
	tls, _ := vless.Outbound["tls"].(map[string]any)
	if tls == nil || tls["reality"] == nil {
		t.Errorf("vless reality tls missing: %#v", vless.Outbound["tls"])
	}
	if vless.Outbound["flow"] != "xtls-rprx-vision" {
		t.Errorf("vless flow missing")
	}

	trojan := nodes[1]
	tr, _ := trojan.Outbound["transport"].(map[string]any)
	if tr == nil || tr["type"] != "ws" {
		t.Errorf("trojan transport = %#v", trojan.Outbound["transport"])
	}
}

func TestBuildConfigIsValid(t *testing.T) {
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	cfg, err := BuildConfig(nodes, nil, nodes[1].Tag, 2080, 9090, "secret")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(cfg, &decoded); err != nil {
		t.Fatalf("decode config: %v", err)
	}
	selectorFound := false
	for _, outbound := range decoded["outbounds"].([]any) {
		group, ok := outbound.(map[string]any)
		if ok && group["tag"] == "proxy" {
			if group["interrupt_exist_connections"] != true {
				t.Fatal("server switch should interrupt existing client connections")
			}
			selectorFound = true
			break
		}
	}
	if !selectorFound {
		t.Fatal("proxy selector not found in config")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, cfg, 0o644); err != nil {
		t.Fatal(err)
	}

	core := filepath.Join("..", "assets", "bin", "sing-box.exe")
	if _, err := os.Stat(core); err != nil {
		t.Skip("core binary not found")
	}
	out, err := exec.Command(core, "check", "-c", path).CombinedOutput()
	if err != nil {
		t.Fatalf("sing-box check failed: %v\n%s", err, out)
	}
	t.Logf("sing-box check: %s", out)
}

func TestBuildConfigWithGeoRulesIsValid(t *testing.T) {
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	rules := []RouteRule{
		{Kind: "geosite", Value: "cn", Target: "direct"},
		{Kind: "geoip", Value: "CN", Target: "direct"},
		{Kind: "domain_suffix", Value: "example.com", Target: "proxy"},
		{Kind: "domain_suffix", Value: "disabled.example", Target: "direct", Disabled: true},
	}
	cfg, err := BuildConfig(nodes, rules, nodes[0].Tag, 2080, 9090, "secret")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if strings.Contains(string(cfg), "disabled.example") {
		t.Fatalf("disabled rule leaked into config: %s", cfg)
	}

	var parsed struct {
		Route struct {
			RuleSet []struct {
				Tag            string `json:"tag"`
				Type           string `json:"type"`
				Format         string `json:"format"`
				URL            string `json:"url"`
				DownloadDetour string `json:"download_detour"`
			} `json:"rule_set"`
			Rules []map[string]any `json:"rules"`
		} `json:"route"`
	}
	if err := json.Unmarshal(cfg, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Route.RuleSet) != 2 {
		t.Fatalf("rule sets = %d, want 2: %s", len(parsed.Route.RuleSet), cfg)
	}
	urls := map[string]bool{}
	for _, set := range parsed.Route.RuleSet {
		if set.Type != "remote" || set.Format != "binary" || set.DownloadDetour != "direct" {
			t.Errorf("bad rule set: %+v", set)
		}
		urls[set.URL] = true
	}
	if !urls["https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/cn.srs"] {
		t.Errorf("geosite URL missing: %v", urls)
	}
	if !urls["https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geoip/cn.srs"] {
		t.Errorf("geoip URL missing: %v", urls)
	}
	foundRuleSet := false
	for _, rule := range parsed.Route.Rules {
		if _, ok := rule["rule_set"]; ok {
			foundRuleSet = true
		}
	}
	if !foundRuleSet {
		t.Fatalf("no rule_set matcher in generated rules: %s", cfg)
	}

	core := filepath.Join("..", "assets", "bin", "sing-box.exe")
	if _, err := os.Stat(core); err != nil {
		t.Skip("core binary not found")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(core, "check", "-c", path).CombinedOutput()
	if err != nil {
		t.Fatalf("sing-box check failed with geo rules: %v\n%s\n%s", err, out, strings.TrimSpace(string(cfg)))
	}
}

func TestBuildConfigWithDNSIsValid(t *testing.T) {
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	core := filepath.Join("..", "assets", "bin", "sing-box.exe")
	_, hasCore := os.Stat(core)

	for _, tc := range []struct {
		name string
		set  Settings
	}{
		{"doh", Settings{DnsMode: "doh"}},
		{"dot", Settings{DnsMode: "dot"}},
		{"fakeip-split", Settings{DnsMode: "doh", FakeIP: true, SplitDNS: true}},
		{"custom-udp", Settings{DnsMode: "custom", DnsServer: "1.1.1.1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			set := tc.set
			set.ActiveNode = nodes[0].Tag
			set.MixedPort = 2080
			set.ClashPort = 9090
			set.ClashSecret = "secret"
			cfg, err := BuildConfigWithSettings(nodes, nil, set, false)
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			var parsed struct {
				DNS   map[string]any `json:"dns"`
				Route struct {
					Resolver string `json:"default_domain_resolver"`
					RuleSet  []any  `json:"rule_set"`
				} `json:"route"`
			}
			if err := json.Unmarshal(cfg, &parsed); err != nil {
				t.Fatal(err)
			}
			if parsed.DNS == nil || parsed.Route.Resolver == "" {
				t.Fatalf("dns block missing: %s", cfg)
			}
			if hasCore != nil {
				return
			}
			dir := t.TempDir()
			path := filepath.Join(dir, "config.json")
			if err := os.WriteFile(path, cfg, 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(core, "check", "-c", path).CombinedOutput()
			if err != nil {
				t.Fatalf("sing-box check failed: %v\n%s\n%s", err, out, strings.TrimSpace(string(cfg)))
			}
		})
	}
}

func TestBypassRUAddsGeoIPRuleSet(t *testing.T) {
	nodes := []Node{{Tag: "node-1", Outbound: map[string]any{"type": "direct"}}}
	set := Settings{
		ActiveNode:  "node-1",
		MixedPort:   2080,
		ClashPort:   9090,
		ClashSecret: "secret",
		BypassRU:    true,
	}
	cfg, err := BuildConfigWithSettings(nodes, nil, set, false)
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Route struct {
			Rules   []map[string]any `json:"rules"`
			RuleSet []map[string]any `json:"rule_set"`
		} `json:"route"`
	}
	if err := json.Unmarshal(cfg, &parsed); err != nil {
		t.Fatal(err)
	}
	hasDomainRule := false
	hasGeoRule := false
	for _, rule := range parsed.Route.Rules {
		if suffix, ok := rule["domain_suffix"].([]any); ok && containsAny(suffix, ".ru", ".xn--p1ai") {
			hasDomainRule = true
		}
		if tags, ok := rule["rule_set"].([]any); ok && containsAny(tags, "geoip-ru") {
			hasGeoRule = true
		}
	}
	if !hasDomainRule || !hasGeoRule {
		t.Fatalf("bypass rules missing: %s", cfg)
	}
	hasRuleSet := false
	for _, rs := range parsed.Route.RuleSet {
		if rs["tag"] == "geoip-ru" {
			hasRuleSet = true
		}
	}
	if !hasRuleSet {
		t.Fatalf("geoip-ru rule set missing: %s", cfg)
	}
}

func containsAny(values []any, want ...string) bool {
	for _, v := range values {
		for _, w := range want {
			if v == w {
				return true
			}
		}
	}
	return false
}
