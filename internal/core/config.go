package core

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// BuildConfig renders a sing-box config for the given nodes.
// Traffic is routed through a selector group so the UI can switch nodes live.
func BuildConfig(nodes []Node, rules []RouteRule, activeTag string, mixedPort, clashPort int, secret string) ([]byte, error) {
	return BuildConfigWithTun(nodes, rules, activeTag, mixedPort, clashPort, secret, false)
}

// BuildConfigWithTun renders a sing-box config with optional TUN inbound.
func BuildConfigWithTun(nodes []Node, rules []RouteRule, activeTag string, mixedPort, clashPort int, secret string, tunMode bool) ([]byte, error) {
	set := Settings{
		ActiveNode:  activeTag,
		MixedPort:   mixedPort,
		ClashPort:   clashPort,
		ClashSecret: secret,
		DnsMode:     "system",
	}
	return BuildConfigWithSettings(nodes, rules, set, tunMode)
}

// BuildConfigWithSettings renders a config using persisted preferences.
func BuildConfigWithSettings(nodes []Node, rules []RouteRule, set Settings, tunMode bool) ([]byte, error) {
	if len(nodes) == 0 {
		return nil, fmt.Errorf("нет доступных узлов")
	}

	tags := make([]string, 0, len(nodes))
	outbounds := make([]map[string]any, 0, len(nodes)+3)
	for _, n := range nodes {
		ob := make(map[string]any, len(n.Outbound)+1)
		for k, v := range n.Outbound {
			ob[k] = v
		}
		ob["tag"] = n.Tag
		outbounds = append(outbounds, ob)
		tags = append(tags, n.Tag)
	}

	activeTag := set.ActiveNode
	if activeTag == "" || !contains(tags, activeTag) {
		activeTag = tags[0]
	}

	selector := map[string]any{
		"type":                        "selector",
		"tag":                         "proxy",
		"outbounds":                   tags,
		"default":                     activeTag,
		"interrupt_exist_connections": true,
	}
	outbounds = append(outbounds,
		selector,
		map[string]any{"type": "direct", "tag": "direct"},
		map[string]any{"type": "block", "tag": "block"},
	)

	routeRules := []map[string]any{
		{"action": "sniff"},
		{"protocol": "dns", "action": "hijack-dns"},
	}
	userRules, ruleSets, finalTarget := SingBoxRules(rules)
	routeRules = append(routeRules, userRules...)
	if set.BypassLAN {
		routeRules = append(routeRules, map[string]any{"ip_is_private": true, "outbound": "direct"})
	}
	if set.BypassRU {
		ensureGeoRuleSet(&ruleSets, "geoip-ru")
		routeRules = append(routeRules,
			map[string]any{"domain_suffix": []string{".ru", ".xn--p1ai"}, "outbound": "direct"},
			map[string]any{"rule_set": []string{"geoip-ru"}, "outbound": "direct"},
		)
	}

	if finalTarget == "" || !contains(tags, finalTarget) && finalTarget != "direct" && finalTarget != "block" && finalTarget != "proxy" {
		finalTarget = "proxy"
	}

	listenAddr := "127.0.0.1"
	if set.AllowLAN {
		listenAddr = "0.0.0.0"
	}
	inbounds := []map[string]any{
		{
			"type":        "mixed",
			"tag":         "mixed-in",
			"listen":      listenAddr,
			"listen_port": set.MixedPort,
		},
	}
	if tunMode {
		tunInbound := map[string]any{
			"type":         "tun",
			"tag":          "tun-in",
			"address":      []string{"172.19.0.1/30"},
			"auto_route":   true,
			"strict_route": true,
			"stack":        "system",
		}
		if set.TunMTU >= 1280 && set.TunMTU <= 65535 {
			tunInbound["mtu"] = set.TunMTU
		}
		inbounds = append(inbounds, tunInbound)
	}

	dnsConfig, resolver := buildDNS(set, &ruleSets)
	route := map[string]any{
		"rules":                 routeRules,
		"final":                 finalTarget,
		"auto_detect_interface": true,
	}
	if resolver != "" {
		route["default_domain_resolver"] = resolver
	}
	if len(ruleSets) > 0 {
		route["rule_set"] = ruleSets
	}

	logLevel := "info"
	switch set.LogLevel {
	case "trace", "debug", "info", "warn", "error":
		logLevel = set.LogLevel
	}

	cfg := map[string]any{
		"log": map[string]any{
			"level":     logLevel,
			"timestamp": true,
		},
		"experimental": map[string]any{
			"clash_api": map[string]any{
				"external_controller": fmt.Sprintf("127.0.0.1:%d", set.ClashPort),
				"secret":              set.ClashSecret,
				"default_mode":        "rule",
			},
		},
		"inbounds":  inbounds,
		"outbounds": outbounds,
		"route":     route,
	}
	if dnsConfig != nil {
		cfg["dns"] = dnsConfig
	}

	return json.MarshalIndent(cfg, "", "  ")
}

func ensureGeoRuleSet(ruleSets *[]map[string]any, tag string) {
	for _, set := range *ruleSets {
		if set["tag"] == tag {
			return
		}
	}
	kind := "geosite"
	value := strings.TrimPrefix(tag, kind+"-")
	*ruleSets = append(*ruleSets, map[string]any{
		"tag":             tag,
		"type":            "remote",
		"format":          "binary",
		"url":             ruleSetURL(kind, value),
		"download_detour": "direct",
	})
}

// buildDNS turns UI-friendly DNS settings into a sing-box dns section.
// It returns the dns config and the resolver tag for route.default_domain_resolver.
func buildDNS(set Settings, ruleSets *[]map[string]any) (map[string]any, string) {
	mode := set.DnsMode
	if mode == "" {
		mode = "system"
	}
	if mode == "system" && !set.FakeIP && !set.SplitDNS {
		return nil, ""
	}

	servers := make([]map[string]any, 0, 3)
	rules := make([]map[string]any, 0, 2)
	resolver := ""

	if set.SplitDNS {
		servers = append(servers, map[string]any{"tag": "local", "type": "local"})
		ensureGeoRuleSet(ruleSets, "geosite-cn")
		rules = append(rules, map[string]any{"rule_set": []string{"geosite-cn"}, "server": "local"})
		if resolver == "" {
			resolver = "local"
		}
	}
	if set.FakeIP {
		servers = append(servers, map[string]any{
			"tag":         "fakeip",
			"type":        "fakeip",
			"inet4_range": "198.18.0.0/15",
			"inet6_range": "fc00::/18",
		})
		rules = append(rules, map[string]any{"query_type": []string{"A", "AAAA"}, "server": "fakeip"})
	}
	if mode != "system" {
		server, tag := dnsUpstream(mode, set.DnsServer)
		if server != nil {
			servers = append(servers, server)
			resolver = tag
		}
	}
	if resolver == "" {
		resolver = "local"
	}

	return map[string]any{
		"servers": servers,
		"rules":   rules,
		"final":   resolver,
	}, resolver
}

func dnsUpstream(mode, raw string) (map[string]any, string) {
	const tag = "kary-dns"
	raw = strings.TrimSpace(raw)

	if mode == "doh" || (mode == "custom" && strings.HasPrefix(raw, "https://")) {
		if raw == "" {
			raw = "https://cloudflare-dns.com/dns-query"
		}
		if !strings.HasPrefix(raw, "https://") {
			raw = "https://" + raw
		}
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			u, _ = url.Parse("https://cloudflare-dns.com/dns-query")
		}
		path := u.Path
		if path == "" {
			path = "/dns-query"
		}
		detour := "proxy"
		if mode == "custom" {
			detour = "direct"
		}
		return map[string]any{
			"tag": tag, "type": "https", "server": u.Host, "path": path, "detour": detour,
		}, tag
	}

	if mode == "dot" || (mode == "custom" && strings.HasPrefix(raw, "tls://")) {
		if raw == "" {
			raw = "tls://cloudflare-dns.com"
		}
		host := strings.TrimPrefix(raw, "tls://")
		host = strings.TrimSuffix(host, "/")
		if i := strings.Index(host, ":"); i >= 0 {
			host = host[:i]
		}
		if host == "" {
			host = "cloudflare-dns.com"
		}
		detour := "proxy"
		if mode == "custom" {
			detour = "direct"
		}
		return map[string]any{
			"tag": tag, "type": "tls", "server": host, "server_port": 853,
			"tls": map[string]any{"enabled": true, "server_name": host}, "detour": detour,
		}, tag
	}

	if raw == "" {
		return nil, ""
	}
	return map[string]any{"tag": tag, "type": "udp", "server": raw, "detour": "direct"}, tag
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
