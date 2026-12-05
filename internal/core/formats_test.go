package core

import (
	"net/http"
	"testing"
)

const remnawaveJSON = `[
  {
    "tag": "🇳🇱 Netherlands",
    "protocol": "vless",
    "settings": {
      "vnext": [
        {
          "address": "nl.example.com",
          "port": 443,
          "users": [
            { "id": "11111111-2222-3333-4444-555555555555", "flow": "xtls-rprx-vision", "encryption": "none" }
          ]
        }
      ]
    },
    "streamSettings": {
      "network": "tcp",
      "security": "reality",
      "realitySettings": {
        "serverName": "cdn.example.com",
        "fingerprint": "chrome",
        "publicKey": "jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0",
        "shortId": "0a1b"
      }
    }
  },
  {
    "tag": "Germany WS",
    "protocol": "trojan",
    "settings": {
      "servers": [ { "address": "de.example.com", "port": 8443, "password": "secret" } ]
    },
    "streamSettings": {
      "network": "ws",
      "security": "tls",
      "tlsSettings": { "serverName": "de.example.com", "alpn": ["h2", "http/1.1"] },
      "wsSettings": { "path": "/tunnel", "headers": { "Host": "de.example.com" } }
    }
  },
  {
    "tag": "direct",
    "protocol": "freedom",
    "settings": {}
  }
]`

func TestParseXrayJSON(t *testing.T) {
	nodes, err := ParseXrayJSON([]byte(remnawaveJSON))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("expected 2 supported nodes, got %d", len(nodes))
	}

	vl := nodes[0]
	if vl.Type != "vless" || vl.Host != "nl.example.com" || vl.Port != 443 {
		t.Fatalf("bad vless node: %+v", vl)
	}
	if vl.Outbound["flow"] != "xtls-rprx-vision" {
		t.Errorf("flow lost: %#v", vl.Outbound)
	}
	tls, _ := vl.Outbound["tls"].(map[string]any)
	reality, _ := tls["reality"].(map[string]any)
	if reality == nil || reality["public_key"] == "" {
		t.Fatalf("reality not converted: %#v", tls)
	}
	if tls["server_name"] != "cdn.example.com" {
		t.Errorf("sni = %v", tls["server_name"])
	}

	tj := nodes[1]
	tr, _ := tj.Outbound["transport"].(map[string]any)
	if tr == nil || tr["path"] != "/tunnel" {
		t.Fatalf("ws transport lost: %#v", tj.Outbound["transport"])
	}
	if tj.Outbound["password"] != "secret" {
		t.Errorf("trojan password lost")
	}
}

func TestParseFullXrayConfig(t *testing.T) {
	cfg := `{"outbounds":[{"tag":"one","protocol":"vmess","settings":{"vnext":[{"address":"vm.example.com","port":443,"users":[{"id":"11111111-2222-3333-4444-555555555555","security":"auto","alterId":0}]}]},"streamSettings":{"network":"grpc","security":"tls","tlsSettings":{"serverName":"vm.example.com"},"grpcSettings":{"serviceName":"grpc"}}},{"protocol":"freedom"}]}`
	nodes, err := ParseXrayJSON([]byte(cfg))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}
	if nodes[0].Type != "vmess" || nodes[0].Outbound["uuid"] == "" {
		t.Fatalf("bad vmess: %+v", nodes[0].Outbound)
	}
	tr, _ := nodes[0].Outbound["transport"].(map[string]any)
	if tr == nil || tr["service_name"] != "grpc" {
		t.Fatalf("grpc transport lost: %#v", nodes[0].Outbound["transport"])
	}
}

func TestParseHeaders(t *testing.T) {
	h := http.Header{}
	h.Set("profile-title", "base64:"+b64("My Provider"))
	h.Set("profile-update-interval", "12")
	h.Set("profile-web-page-url", "https://sub.example.com/page")
	h.Set("subscription-userinfo", "upload=1073741824; download=9663676416; total=107374182400; expire=1801526400")

	meta := ParseHeaders(h)
	if meta.Title != "My Provider" {
		t.Errorf("title = %q", meta.Title)
	}
	if meta.Used != 1073741824+9663676416 {
		t.Errorf("used = %d", meta.Used)
	}
	if meta.Total != 107374182400 {
		t.Errorf("total = %d", meta.Total)
	}
	if meta.Expire != 1801526400 {
		t.Errorf("expire = %d", meta.Expire)
	}
	if meta.UpdateInterval != 12 {
		t.Errorf("interval = %d", meta.UpdateInterval)
	}
}

func TestParseResponseDetectsFormat(t *testing.T) {
	h := http.Header{}
	h.Set("subscription-userinfo", "upload=0; download=0; total=0; expire=0")

	nodes, _, meta, err := ParseResponse([]byte(remnawaveJSON), h, "")
	if err != nil {
		t.Fatalf("json response: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("json nodes = %d", len(nodes))
	}
	if meta.Title != "" {
		t.Errorf("unexpected title %q", meta.Title)
	}

	nodes, _, _, err = ParseResponse([]byte(sampleLinks), h, "")
	if err != nil {
		t.Fatalf("links response: %v", err)
	}
	if len(nodes) != 4 {
		t.Fatalf("link nodes = %d", len(nodes))
	}
}

func TestParseResponseReadsHappMetadataFromBody(t *testing.T) {
	announcement := "Трафик обнуляется 1-го числа. Для мобильного интернета сервера ниже основных."
	body := "#profile-title: GrulVPN\n" +
		"#announce: base64:" + b64(announcement) + "\n" +
		"#support-url: https://t.me/grulvpn\n" +
		"#profile-web-page-url: https://grulink.de/\n" +
		"#subscription-userinfo: upload=10; download=20; total=1000; expire=1800000000\n" +
		sampleLinks

	for _, tc := range []struct {
		name string
		body string
	}{
		{name: "plain links", body: body},
		{name: "base64 links", body: b64(body)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nodes, _, meta, err := ParseResponse([]byte(tc.body), nil, "")
			if err != nil {
				t.Fatalf("parse response: %v", err)
			}
			if len(nodes) != 4 {
				t.Fatalf("nodes = %d, want 4", len(nodes))
			}
			if meta.Title != "GrulVPN" || meta.Description != announcement {
				t.Errorf("title/description = %q / %q", meta.Title, meta.Description)
			}
			if meta.SupportURL != "https://t.me/grulvpn" || meta.WebPage != "https://grulink.de/" {
				t.Errorf("support/webpage = %q / %q", meta.SupportURL, meta.WebPage)
			}
			if meta.Used != 30 || meta.Total != 1000 || meta.Expire != 1800000000 {
				t.Errorf("traffic metadata = %+v", meta)
			}
		})
	}
}

func b64(s string) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var out []byte
	data := []byte(s)
	for i := 0; i < len(data); i += 3 {
		var chunk [3]byte
		n := copy(chunk[:], data[i:])
		out = append(out, alphabet[chunk[0]>>2])
		out = append(out, alphabet[(chunk[0]&0x03)<<4|chunk[1]>>4])
		if n > 1 {
			out = append(out, alphabet[(chunk[1]&0x0f)<<2|chunk[2]>>6])
		} else {
			out = append(out, '=')
		}
		if n > 2 {
			out = append(out, alphabet[chunk[2]&0x3f])
		} else {
			out = append(out, '=')
		}
	}
	return string(out)
}

func TestJSONNodesSurviveRestart(t *testing.T) {
	nodes, err := ParseXrayJSON([]byte(remnawaveJSON))
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	store := NewStore(dir)
	if err := store.SaveProfiles([]Profile{{ID: "p", Name: "remna", UpdatedAt: Touch(), Nodes: nodes}}); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.LoadProfiles()
	if err != nil {
		t.Fatal(err)
	}
	loaded[0].Nodes = Hydrate(loaded[0].Nodes)

	if len(loaded[0].Nodes) != 2 {
		t.Fatalf("nodes = %d", len(loaded[0].Nodes))
	}
	for _, n := range loaded[0].Nodes {
		if n.Outbound == nil {
			t.Fatalf("outbound lost after reload for %q", n.Name)
		}
	}

	cfg, err := BuildConfig(loaded[0].Nodes, nil, loaded[0].Nodes[0].Tag, 2080, 9090, "s")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(cfg) == 0 {
		t.Fatal("empty config")
	}
}
