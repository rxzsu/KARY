package core

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ParseXrayJSON converts an Xray/V2Ray style config (as served by Remnawave
// with serveJsonAtBaseSubscription) into sing-box nodes.
// Accepts a bare outbound object, an array of outbounds, or a full config.
func ParseXrayJSON(data []byte) ([]Node, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil, fmt.Errorf("пустой ответ")
	}

	var raw any
	if err := json.Unmarshal([]byte(trimmed), &raw); err != nil {
		return nil, fmt.Errorf("json подписки: %w", err)
	}

	var outbounds []any
	switch v := raw.(type) {
	case []any:
		outbounds = v
	case map[string]any:
		if list, ok := v["outbounds"].([]any); ok {
			outbounds = list
		} else {
			outbounds = []any{v}
		}
	default:
		return nil, fmt.Errorf("неизвестный формат json")
	}

	nodes := make([]Node, 0, len(outbounds))
	seen := map[string]int{}

	for _, item := range outbounds {
		ob, ok := item.(map[string]any)
		if !ok {
			continue
		}
		node, err := convertXrayOutbound(ob)
		if err != nil || node == nil {
			continue
		}
		base := slug(node.Name)
		if base == "" {
			base = node.Type
		}
		if n, ok := seen[base]; ok {
			seen[base] = n + 1
			base = fmt.Sprintf("%s-%d", base, n+1)
		} else {
			seen[base] = 1
		}
		node.Tag = base
		node.Outbound["tag"] = base
		nodes = append(nodes, *node)
	}

	if len(nodes) == 0 {
		return nil, fmt.Errorf("в json нет поддерживаемых outbound")
	}
	return nodes, nil
}

func convertXrayOutbound(ob map[string]any) (*Node, error) {
	proto, _ := ob["protocol"].(string)
	proto = strings.ToLower(proto)
	if proto == "" {
		return nil, fmt.Errorf("no protocol")
	}

	settings, _ := ob["settings"].(map[string]any)
	stream, _ := ob["streamSettings"].(map[string]any)
	name, _ := ob["tag"].(string)
	if name == "" {
		name = proto
	}

	out := map[string]any{"type": proto}
	var host string
	var port int

	switch proto {
	case "vless":
		vnext := firstMap(settings, "vnext")
		if vnext == nil {
			return nil, fmt.Errorf("vless without vnext")
		}
		host = str(vnext["address"])
		port = toInt(vnext["port"])
		user := firstMap(vnext, "users")
		if user == nil || host == "" || port == 0 {
			return nil, fmt.Errorf("bad vless")
		}
		out["server"] = host
		out["server_port"] = port
		out["uuid"] = str(user["id"])
		if flow := str(user["flow"]); flow != "" {
			out["flow"] = flow
		}
	case "vmess":
		vnext := firstMap(settings, "vnext")
		if vnext == nil {
			return nil, fmt.Errorf("vmess without vnext")
		}
		host = str(vnext["address"])
		port = toInt(vnext["port"])
		user := firstMap(vnext, "users")
		if user == nil || host == "" || port == 0 {
			return nil, fmt.Errorf("bad vmess")
		}
		security := str(user["security"])
		if security == "" {
			security = "auto"
		}
		out["server"] = host
		out["server_port"] = port
		out["uuid"] = str(user["id"])
		out["security"] = security
		out["alter_id"] = toInt(user["alterId"])
	case "trojan":
		srv := firstMap(settings, "servers")
		if srv == nil {
			return nil, fmt.Errorf("trojan without servers")
		}
		host = str(srv["address"])
		port = toInt(srv["port"])
		if host == "" || port == 0 {
			return nil, fmt.Errorf("bad trojan")
		}
		out["server"] = host
		out["server_port"] = port
		out["password"] = str(srv["password"])
	case "shadowsocks":
		srv := firstMap(settings, "servers")
		if srv == nil {
			return nil, fmt.Errorf("ss without servers")
		}
		host = str(srv["address"])
		port = toInt(srv["port"])
		if host == "" || port == 0 {
			return nil, fmt.Errorf("bad ss")
		}
		out["server"] = host
		out["server_port"] = port
		out["method"] = str(srv["method"])
		out["password"] = str(srv["password"])
	default:
		// freedom / blackhole / dns / wireguard and friends are not endpoints we expose
		return nil, fmt.Errorf("unsupported protocol %s", proto)
	}

	if stream != nil {
		if tr := xrayTransport(stream); tr != nil {
			out["transport"] = tr
		} else if net := strings.ToLower(str(stream["network"])); net == "xhttp" || net == "splithttp" {
			return nil, fmt.Errorf("xhttp transport is not supported by sing-box")
		}
		if tls := xrayTLS(stream, host); tls != nil {
			out["tls"] = tls
		}
	}

	return &Node{
		Name:     name,
		Type:     proto,
		Host:     host,
		Port:     port,
		Outbound: out,
		Delay:    -1,
	}, nil
}

func xrayTLS(stream map[string]any, fallbackHost string) map[string]any {
	security := strings.ToLower(str(stream["security"]))
	switch security {
	case "tls":
		ts, _ := stream["tlsSettings"].(map[string]any)
		tls := map[string]any{"enabled": true}
		if ts != nil {
			if sni := str(ts["serverName"]); sni != "" {
				tls["server_name"] = sni
			} else if fallbackHost != "" {
				tls["server_name"] = fallbackHost
			}
			if b, ok := ts["allowInsecure"].(bool); ok && b {
				tls["insecure"] = true
			}
			if alpn := strSlice(ts["alpn"]); len(alpn) > 0 {
				tls["alpn"] = alpn
			}
			if fp := str(ts["fingerprint"]); fp != "" {
				tls["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
			}
		}
		return tls
	case "reality":
		rs, _ := stream["realitySettings"].(map[string]any)
		tls := map[string]any{"enabled": true}
		if rs == nil {
			return tls
		}
		if sni := str(rs["serverName"]); sni != "" {
			tls["server_name"] = sni
		}
		fp := str(rs["fingerprint"])
		if fp == "" {
			fp = "chrome"
		}
		tls["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
		reality := map[string]any{"enabled": true}
		if pk := str(rs["publicKey"]); pk != "" {
			reality["public_key"] = pk
		}
		if sid := str(rs["shortId"]); sid != "" {
			reality["short_id"] = sid
		}
		tls["reality"] = reality
		return tls
	default:
		return nil
	}
}

func xrayTransport(stream map[string]any) map[string]any {
	network := strings.ToLower(str(stream["network"]))
	switch network {
	case "ws":
		ws, _ := stream["wsSettings"].(map[string]any)
		tr := map[string]any{"type": "ws", "path": "/"}
		if ws != nil {
			if p := str(ws["path"]); p != "" {
				tr["path"] = p
			}
			if headers, ok := ws["headers"].(map[string]any); ok {
				if h := str(headers["Host"]); h != "" {
					tr["headers"] = map[string]any{"Host": h}
				}
			}
		}
		return tr
	case "grpc":
		gs, _ := stream["grpcSettings"].(map[string]any)
		tr := map[string]any{"type": "grpc"}
		if gs != nil {
			if s := str(gs["serviceName"]); s != "" {
				tr["service_name"] = s
			}
		}
		return tr
	case "http", "h2":
		hs, _ := stream["httpSettings"].(map[string]any)
		tr := map[string]any{"type": "http", "path": "/"}
		if hs != nil {
			if p := str(hs["path"]); p != "" {
				tr["path"] = p
			}
			if hosts := strSlice(hs["host"]); len(hosts) > 0 {
				tr["host"] = hosts
			}
		}
		return tr
	case "httpupgrade":
		hu, _ := stream["httpupgradeSettings"].(map[string]any)
		tr := map[string]any{"type": "httpupgrade", "path": "/"}
		if hu != nil {
			if p := str(hu["path"]); p != "" {
				tr["path"] = p
			}
			if h := str(hu["host"]); h != "" {
				tr["host"] = h
			}
		}
		return tr
	default:
		return nil
	}
}

func firstMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	list, ok := m[key].([]any)
	if !ok || len(list) == 0 {
		return nil
	}
	out, _ := list[0].(map[string]any)
	return out
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func strSlice(v any) []string {
	list, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}
