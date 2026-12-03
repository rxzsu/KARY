package core

import (
	"os"
	"os/exec"
	"path/filepath"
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
