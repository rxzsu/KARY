package core

import (
	"bytes"
	"crypto/rsa"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/metacubex/age"
	"github.com/metacubex/age/armor"
)

// Real vectors published by the happwn project (crypt4 and crypt5).
const (
	happCrypt4Payload = "LOlGv0ZXi8lPDPNEPT4NjoA5GOck+iV4io1Rhmd8GS13HmQ0h7mHwylUdicX6/JFvXeAq/H/XoHbYNU1DT9pVaUjY82tmTqh42FkxZ5GzHmu45tobtPeM5fjabS3JcGTiNVO/a8YtBhpcnLFD/wZ7Ie3koAJlrWXUDmeDAxLsL649WLBE0JtN3Yehnsxh+0MG8BHSvUQDrxAW5X4A6JvRvGjZ2Nt/vvSuLQNrY8intgYlcATaDNhAcGZWIcXESe6sf8CGTbY5KIRmr2+uBERoDOvulDtHzeZxUxODoq3qPbVjURI5vUYm6o4p5KAaTDPQG2ZbJWA2uEsOogbaRCo9oxIkF/vMIBMd5IKy6KQd4Ug6KR0qqHByhcQtJc3CcPQnix7dDYLYEcnK0qP+eCYMtdLl4+o4eKPrmx5dPPdrKcp83SOvhYbm9g6MGlyqyCfh8IdO5zfGQB6MnjTzpRUKan32iFiuTBPDzFOL1aAyoA17/ZloRG+jVUYPNjqxczvUxPojruZkmA0I9FJFL/zgtE5FAUd7WBHTwBkSKHOEiPMePZfHizP+J22ZlSgSCnTOiwcyKYGiQLf7TbKsuUmqn29zidStjmMkKOEkjk21yuiD6QUDnZnGko79Jg67m3/hk4/km12ZOqH9V64T+p67/NqR0/KVIXA/jrvbtL4H2s="
	happCrypt5Payload = "neirLBO3s2Y9dNfS0s14I20jIyBax2hdTEBzyJCM4og3aIxdvMC8+ocHYSeouvAtcztQV6TogDHy/CFp9KokhGguo/KptKbd4haxc6AwQOA7cT1nmGOhaXwOBS2PrUPIllVeS2wwMUGeCSI/9CfO0lSB4Wd70=rybuRkSgvpp+gKKJLC2sFFqH4VOwalpFPy2HFcpebqEaoFGG5xsp6BmAxaoseVfuiDZx1Y7qbv9JdBB1jWV17sVU7PQLkcSxlQA9/NLerxQfSWFQUBPgwroA0QAyLxaqc43GJHhZl0ozxhZ2LqnEVXJ+7186i78l4RI43qvazSzSY78k3hh6dcxwwVS9l/vBeSu1gWPp606cRDOwnR8f50WQ1zY+/hzkBfJDX59tLxwhV4c9ZKfIOTQdzW7sYqp2BO5QacpMZZDMc+u/m/RHkrKwIJVUhupSNHQ2nxntXW/i8FGlm8NCg21dSQ+go29N6tef9iTeU6+jugQ5c620uOuY5VzH99G1V6oZtWooCcdIiStC1GFB8cXHb5Q0uDaf288YporSMR7BJwlAgfa1ry/vcd9IDrGXFvhgITSw8BmAKlSK8B/84SxAbgEBZdaBR7I7+MQG/5VY8VKTA8aFSAy/N+e5NVeRoGZZKj2+bQhx2jic8CeVIuHV8XKpNEQfceSQhpIutyWsMSnG9SEWzxjGTs3sDvjSA/B1j3uMK2HAR+WfHXfOALjQD2shSI5GtomGoKZqD147uqbUlTGwdI4FCBAxg28rJh2zG+5CRC33R9VwLh3oMQuIzNn8BujyGfV5MNPa6A5diRrNvpLUpVIM3yUgYTrQ2+VUA4h4ibg=Abftjv"
)

func TestDecryptHappCrypt4(t *testing.T) {
	out, err := DecryptHappLink("happ://crypt4/" + happCrypt4Payload)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if out != "https://premiumt.shop/sub/5ESXeShpoSc_mbKK" {
		t.Fatalf("got %q", out)
	}
}

func TestDecryptHappCrypt5(t *testing.T) {
	out, err := DecryptHappLink("happ://crypt5/" + happCrypt5Payload)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if out != "https://ph4nt0m.megafaber.ru/sub/djMsMTA1LDE3ODAyMzg0NjIf6ec469212" {
		t.Fatalf("got %q", out)
	}
}

func TestIsHappLink(t *testing.T) {
	if !IsHappLink("happ://crypt/abc") || !IsHappLink("happ://crypt5/abc") {
		t.Fatal("should detect happ links")
	}
	if IsHappLink("https://example.com/sub") {
		t.Fatal("false positive")
	}
}

func encryptAgeForTest(t *testing.T, plaintext string) (string, string) {
	t.Helper()
	id, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	aw := armor.NewWriter(&buf)
	w, err := age.Encrypt(aw, id.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(plaintext)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := aw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String(), id.String()
}

func TestAgeRoundTrip(t *testing.T) {
	armored, secret := encryptAgeForTest(t, sampleLinks)

	if !IsAgeEncrypted([]byte(armored)) {
		t.Fatal("armor not detected")
	}

	nodes, _, meta, err := ParseResponse([]byte(armored), nil, secret)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(nodes) != 4 {
		t.Fatalf("nodes = %d", len(nodes))
	}
	_ = meta
}

func TestAgeWithoutKeyFails(t *testing.T) {
	armored, _ := encryptAgeForTest(t, sampleLinks)
	if _, _, _, err := ParseResponse([]byte(armored), nil, ""); err == nil {
		t.Fatal("expected an error without a key")
	}
}

func TestAgeWrongKeyFails(t *testing.T) {
	armored, _ := encryptAgeForTest(t, sampleLinks)
	_, otherSecret := encryptAgeForTest(t, "x")
	if _, _, _, err := ParseResponse([]byte(armored), nil, otherSecret); err == nil {
		t.Fatal("expected an error with a foreign key")
	}
}

const clashProfile = `
port: 7890
mode: rule
proxies:
  - name: "NL Reality"
    type: vless
    server: nl.example.com
    port: 443
    uuid: 11111111-2222-3333-4444-555555555555
    network: tcp
    tls: true
    servername: cdn.example.com
    flow: xtls-rprx-vision
    client-fingerprint: chrome
    reality-opts:
      public-key: jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0
      short-id: "0a1b"
  - name: "DE WS"
    type: trojan
    server: de.example.com
    port: 8443
    password: secret
    network: ws
    sni: de.example.com
    skip-cert-verify: true
    ws-opts:
      path: /tunnel
      headers:
        Host: de.example.com
  - name: "JP SS"
    type: ss
    server: jp.example.com
    port: 8388
    cipher: aes-256-gcm
    password: pass
  - name: "Relay"
    type: wireguard
    server: wg.example.com
    port: 51820

proxy-groups:
  - name: Proxy
    type: select
    proxies: [NL Reality, DE WS, JP SS]

rules:
  - DOMAIN-SUFFIX,google.com,Proxy
  - DOMAIN,api.example.com,DIRECT
  - IP-CIDR,10.0.0.0/8,DIRECT,no-resolve
  - GEOIP,CN,DIRECT
  - GEOSITE,youtube,Proxy
  - PROCESS-NAME,Telegram.exe,Proxy
  - DST-PORT,25,REJECT
  - MATCH,Proxy
`

func TestParseClashYAML(t *testing.T) {
	if !LooksLikeClashYAML([]byte(clashProfile)) {
		t.Fatal("clash profile not detected")
	}

	nodes, rules, err := ParseClashYAML([]byte(clashProfile))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(nodes) != 3 {
		t.Fatalf("nodes = %d, want 3 (wireguard skipped)", len(nodes))
	}

	nl := nodes[0]
	if nl.Type != "vless" || nl.Outbound["flow"] != "xtls-rprx-vision" {
		t.Fatalf("bad vless: %#v", nl.Outbound)
	}
	tls, _ := nl.Outbound["tls"].(map[string]any)
	reality, _ := tls["reality"].(map[string]any)
	if reality == nil || reality["short_id"] != "0a1b" {
		t.Fatalf("reality lost: %#v", tls)
	}

	de := nodes[1]
	tr, _ := de.Outbound["transport"].(map[string]any)
	if tr == nil || tr["path"] != "/tunnel" {
		t.Fatalf("ws lost: %#v", de.Outbound["transport"])
	}

	if len(rules) != 8 {
		t.Fatalf("rules = %d, want 8 (including GEOIP/GEOSITE): %#v", len(rules), rules)
	}
	if rules[0].Kind != "domain_suffix" || rules[0].Target != "proxy" {
		t.Errorf("rule 0 = %#v", rules[0])
	}
	if rules[1].Target != "direct" {
		t.Errorf("DIRECT not mapped: %#v", rules[1])
	}
	if rules[3].Kind != "geoip" || rules[3].Value != "CN" {
		t.Errorf("GEOIP not mapped: %#v", rules[3])
	}
	if rules[4].Kind != "geosite" || rules[4].Value != "youtube" {
		t.Errorf("GEOSITE not mapped: %#v", rules[4])
	}
	if rules[6].Target != "block" {
		t.Errorf("REJECT not mapped: %#v", rules[6])
	}
	if rules[7].Kind != "final" {
		t.Errorf("MATCH not mapped: %#v", rules[7])
	}
}

func TestClashConfigIsValid(t *testing.T) {
	core := filepath.Join("..", "assets", "bin", "sing-box.exe")
	if _, err := os.Stat(core); err != nil {
		t.Skip("core binary not found")
	}

	nodes, rules, err := ParseClashYAML([]byte(clashProfile))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := BuildConfig(nodes, rules, nodes[0].Tag, 2080, 9090, "secret")
	if err != nil {
		t.Fatal(err)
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
}

func TestHappCrypt4RoundTrip(t *testing.T) {
	if err := loadHappKeys(); err != nil {
		t.Fatal(err)
	}
	key := happPKCS1[3]
	want := "https://provider.example/sub/abcdef"

	var cipher []byte
	chunk := key.Size() - 11
	for i := 0; i < len(want); i += chunk {
		end := i + chunk
		if end > len(want) {
			end = len(want)
		}
		enc, err := rsa.EncryptPKCS1v15(nil, &key.PublicKey, []byte(want[i:end]))
		if err != nil {
			t.Fatal(err)
		}
		cipher = append(cipher, enc...)
	}

	link := "happ://crypt4/" + base64.StdEncoding.EncodeToString(cipher)
	got, err := DecryptHappLink(link)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
