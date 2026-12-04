package core

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

// clashConfig is the subset of a Clash/mihomo profile we understand.
type clashConfig struct {
	Proxies     []map[string]any `yaml:"proxies"`
	ProxyGroups []map[string]any `yaml:"proxy-groups"`
	Rules       []string         `yaml:"rules"`
}

// LooksLikeClashYAML is a cheap format probe for `?format=clash` responses.
func LooksLikeClashYAML(body []byte) bool {
	text := string(body)
	if strings.HasPrefix(strings.TrimSpace(text), "{") || strings.HasPrefix(strings.TrimSpace(text), "[") {
		return false
	}
	return strings.Contains(text, "proxies:") || strings.Contains(text, "proxy-groups:")
}

// ParseClashYAML converts a Clash/mihomo profile into nodes and routing rules.
func ParseClashYAML(body []byte) ([]Node, []RouteRule, error) {
	var cfg clashConfig
	if err := yaml.Unmarshal(body, &cfg); err != nil {
		return nil, nil, fmt.Errorf("yaml подписки: %w", err)
	}
	if len(cfg.Proxies) == 0 {
		return nil, nil, fmt.Errorf("в yaml нет proxies")
	}

	nodes := make([]Node, 0, len(cfg.Proxies))
	seen := map[string]int{}
	byName := map[string]string{}

	for _, p := range cfg.Proxies {
		node, err := convertClashProxy(p)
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
		byName[strings.ToLower(node.Name)] = base
		nodes = append(nodes, *node)
	}
	if len(nodes) == 0 {
		return nil, nil, fmt.Errorf("в yaml нет поддерживаемых прокси")
	}

	// A select group defines what the UI exposes as the main selector.
	groupName := ""
	if len(cfg.ProxyGroups) > 0 {
		for _, g := range cfg.ProxyGroups {
			if strings.EqualFold(str(g["type"]), "select") {
				groupName = str(g["name"])
				break
			}
		}
	}

	rules := convertClashRules(cfg.Rules, byName, groupName)
	return nodes, rules, nil
}

func convertClashProxy(p map[string]any) (*Node, error) {
	typ := strings.ToLower(str(p["type"]))
	name := str(p["name"])
	host := str(p["server"])
	port := toInt(p["port"])
	if host == "" || port == 0 {
		return nil, fmt.Errorf("bad proxy")
	}
	if name == "" {
		name = fmt.Sprintf("%s:%d", host, port)
	}

	out := map[string]any{
		"type":        typ,
		"server":      host,
		"server_port": port,
	}

	switch typ {
	case "vless":
		out["type"] = "vless"
		out["uuid"] = str(p["uuid"])
		if flow := str(p["flow"]); flow != "" {
			out["flow"] = flow
		}
		if pkt := str(p["packet-encoding"]); pkt != "" {
			out["packet_encoding"] = pkt
		}
	case "vmess":
		out["type"] = "vmess"
		out["uuid"] = str(p["uuid"])
		cipher := str(p["cipher"])
		if cipher == "" {
			cipher = "auto"
		}
		out["security"] = cipher
		out["alter_id"] = toInt(p["alterId"])
	case "trojan":
		out["type"] = "trojan"
		out["password"] = str(p["password"])
	case "ss", "shadowsocks":
		out["type"] = "shadowsocks"
		out["method"] = str(p["cipher"])
		out["password"] = str(p["password"])
		if plugin := str(p["plugin"]); plugin != "" {
			plug := map[string]any{"type": plugin}
			if opts, ok := p["plugin-opts"].(map[string]any); ok {
				for k, v := range opts {
					plug[k] = v
				}
			}
			out["plugin"] = plug
		}
	case "hysteria2", "hy2":
		out["type"] = "hysteria2"
		out["password"] = str(p["password"])
		if obfs := str(p["obfs"]); obfs != "" {
			out["obfs"] = map[string]any{"type": obfs, "password": str(p["obfs-password"])}
		}
	case "tuic":
		out["type"] = "tuic"
		out["uuid"] = str(p["uuid"])
		out["password"] = str(p["password"])
		if cc := str(p["congestion-controller"]); cc != "" {
			out["congestion_control"] = cc
		}
	default:
		return nil, fmt.Errorf("unsupported type %s", typ)
	}

	if tls := clashTLS(p, host); tls != nil {
		out["tls"] = tls
	}
	if tr := clashTransport(p); tr != nil {
		out["transport"] = tr
	}

	return &Node{
		Name:     name,
		Type:     str(out["type"]),
		Host:     host,
		Port:     port,
		Outbound: out,
		Delay:    -1,
	}, nil
}

func clashTLS(p map[string]any, fallbackHost string) map[string]any {
	enabled, _ := p["tls"].(bool)
	reality, _ := p["reality-opts"].(map[string]any)
	if !enabled && reality == nil {
		return nil
	}

	tls := map[string]any{"enabled": true}
	sni := str(p["servername"])
	if sni == "" {
		sni = str(p["sni"])
	}
	if sni != "" {
		tls["server_name"] = sni
	} else if fallbackHost != "" {
		tls["server_name"] = fallbackHost
	}
	if skip, ok := p["skip-cert-verify"].(bool); ok && skip {
		tls["insecure"] = true
	}
	if alpn := strSlice(p["alpn"]); len(alpn) > 0 {
		tls["alpn"] = alpn
	}
	if fp := str(p["client-fingerprint"]); fp != "" {
		tls["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
	}
	if reality != nil {
		realityCfg := map[string]any{"enabled": true}
		if pk := str(reality["public-key"]); pk != "" {
			realityCfg["public_key"] = pk
		}
		if sid := str(reality["short-id"]); sid != "" {
			realityCfg["short_id"] = sid
		}
		tls["reality"] = realityCfg
	}
	return tls
}

func clashTransport(p map[string]any) map[string]any {
	network := strings.ToLower(str(p["network"]))
	switch network {
	case "ws":
		tr := map[string]any{"type": "ws", "path": "/"}
		if opts, ok := p["ws-opts"].(map[string]any); ok {
			if path := str(opts["path"]); path != "" {
				tr["path"] = path
			}
			if headers, ok := opts["headers"].(map[string]any); ok {
				if h := str(headers["Host"]); h != "" {
					tr["headers"] = map[string]any{"Host": h}
				}
			}
		}
		return tr
	case "grpc":
		tr := map[string]any{"type": "grpc"}
		if opts, ok := p["grpc-opts"].(map[string]any); ok {
			if s := str(opts["grpc-service-name"]); s != "" {
				tr["service_name"] = s
			}
		}
		return tr
	case "h2", "http":
		tr := map[string]any{"type": "http", "path": "/"}
		if opts, ok := p["h2-opts"].(map[string]any); ok {
			if path := str(opts["path"]); path != "" {
				tr["path"] = path
			}
			if hosts := strSlice(opts["host"]); len(hosts) > 0 {
				tr["host"] = hosts
			}
		}
		return tr
	case "httpupgrade":
		tr := map[string]any{"type": "httpupgrade", "path": "/"}
		if opts, ok := p["httpupgrade-opts"].(map[string]any); ok {
			if path := str(opts["path"]); path != "" {
				tr["path"] = path
			}
			if h := str(opts["host"]); h != "" {
				tr["host"] = h
			}
		}
		return tr
	default:
		return nil
	}
}

// convertClashRules maps Clash rule syntax onto our simplified route rules.
func convertClashRules(lines []string, byName map[string]string, groupName string) []RouteRule {
	rules := make([]RouteRule, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 2 {
			continue
		}
		kind := strings.ToUpper(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])
		target := ""
		if len(parts) >= 3 {
			target = strings.TrimSpace(parts[2])
		}
		if kind == "MATCH" || kind == "FINAL" {
			// MATCH,Proxy has no condition field
			target = value
		}

		resolved := resolveTarget(target, byName, groupName)
		if resolved == "" {
			continue
		}

		switch kind {
		case "DOMAIN":
			rules = append(rules, RouteRule{Kind: "domain", Value: value, Target: resolved})
		case "DOMAIN-SUFFIX":
			rules = append(rules, RouteRule{Kind: "domain_suffix", Value: value, Target: resolved})
		case "DOMAIN-KEYWORD":
			rules = append(rules, RouteRule{Kind: "domain_keyword", Value: value, Target: resolved})
		case "IP-CIDR", "IP-CIDR6":
			rules = append(rules, RouteRule{Kind: "ip_cidr", Value: value, Target: resolved})
		case "SRC-IP-CIDR":
			rules = append(rules, RouteRule{Kind: "source_ip_cidr", Value: value, Target: resolved})
		case "GEOIP":
			rules = append(rules, RouteRule{Kind: "geoip", Value: value, Target: resolved})
		case "GEOSITE":
			rules = append(rules, RouteRule{Kind: "geosite", Value: value, Target: resolved})
		case "PROCESS-NAME":
			rules = append(rules, RouteRule{Kind: "process_name", Value: value, Target: resolved})
		case "DST-PORT":
			rules = append(rules, RouteRule{Kind: "port", Value: value, Target: resolved})
		case "MATCH", "FINAL":
			rules = append(rules, RouteRule{Kind: "final", Value: "", Target: resolved})
		}
	}
	return rules
}

func resolveTarget(target string, byName map[string]string, groupName string) string {
	if target == "" {
		return ""
	}
	switch strings.ToUpper(target) {
	case "DIRECT":
		return "direct"
	case "REJECT", "REJECT-DROP":
		return "block"
	}
	if groupName != "" && strings.EqualFold(target, groupName) {
		return "proxy"
	}
	if tag, ok := byName[strings.ToLower(target)]; ok {
		return tag
	}
	// unknown group or provider: send through the main selector
	return "proxy"
}

const ruleSetBaseURL = "https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo"

func ruleSetSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '-':
			return r
		default:
			return '-'
		}
	}, value)
}

func ruleSetTag(kind, value string) string {
	return kind + "-" + ruleSetSlug(value)
}

func ruleSetURL(kind, value string) string {
	return ruleSetBaseURL + "/" + kind + "/" + strings.ToLower(strings.TrimSpace(value)) + ".srs"
}

// SingBoxRules renders stored route rules and the remote rule sets they need.
func SingBoxRules(rules []RouteRule) ([]map[string]any, []map[string]any, string) {
	out := make([]map[string]any, 0, len(rules))
	ruleSets := make([]map[string]any, 0)
	seen := make(map[string]bool)
	final := ""
	for _, r := range rules {
		if r.Disabled {
			continue
		}
		if r.Kind == "final" {
			final = r.Target
			continue
		}
		rule := map[string]any{
			"action":   "route",
			"outbound": r.Target,
		}
		switch r.Kind {
		case "domain":
			rule["domain"] = []string{r.Value}
		case "domain_suffix":
			rule["domain_suffix"] = []string{r.Value}
		case "domain_keyword":
			rule["domain_keyword"] = []string{r.Value}
		case "ip_cidr":
			rule["ip_cidr"] = []string{r.Value}
		case "source_ip_cidr":
			rule["source_ip_cidr"] = []string{r.Value}
		case "geoip", "geosite":
			tag := ruleSetTag(r.Kind, r.Value)
			if !seen[tag] {
				seen[tag] = true
				ruleSets = append(ruleSets, map[string]any{
					"tag":             tag,
					"type":            "remote",
					"format":          "binary",
					"url":             ruleSetURL(r.Kind, r.Value),
					"download_detour": "direct",
				})
			}
			rule["rule_set"] = []string{tag}
		case "process_name":
			rule["process_name"] = []string{r.Value}
		case "port":
			if p, err := strconv.Atoi(r.Value); err == nil {
				rule["port"] = []int{p}
			} else {
				continue
			}
		default:
			continue
		}
		out = append(out, rule)
	}
	return out, ruleSets, final
}
