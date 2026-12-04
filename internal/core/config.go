package core

import (
	"encoding/json"
	"fmt"
)

// BuildConfig renders a sing-box config for the given nodes.
// Traffic is routed through a selector group so the UI can switch nodes live.
func BuildConfig(nodes []Node, rules []RouteRule, activeTag string, mixedPort, clashPort int, secret string) ([]byte, error) {
	return BuildConfigWithTun(nodes, rules, activeTag, mixedPort, clashPort, secret, false)
}

// BuildConfigWithTun renders a sing-box config with optional TUN inbound.
func BuildConfigWithTun(nodes []Node, rules []RouteRule, activeTag string, mixedPort, clashPort int, secret string, tunMode bool) ([]byte, error) {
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

	if activeTag == "" || !contains(tags, activeTag) {
		activeTag = tags[0]
	}

	selector := map[string]any{
		"type":      "selector",
		"tag":       "proxy",
		"outbounds": tags,
		"default":   activeTag,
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
	routeRules = append(routeRules, map[string]any{"ip_is_private": true, "outbound": "direct"})

	if finalTarget == "" || !contains(tags, finalTarget) && finalTarget != "direct" && finalTarget != "block" && finalTarget != "proxy" {
		finalTarget = "proxy"
	}

	inbounds := []map[string]any{
		{
			"type":        "mixed",
			"tag":         "mixed-in",
			"listen":      "127.0.0.1",
			"listen_port": mixedPort,
		},
	}
	if tunMode {
		inbounds = append(inbounds, map[string]any{
			"type":         "tun",
			"tag":          "tun-in",
			"address":      []string{"172.19.0.1/30"},
			"auto_route":   true,
			"strict_route": true,
			"stack":        "system",
		})
	}

	route := map[string]any{
		"rules":                 routeRules,
		"final":                 finalTarget,
		"auto_detect_interface": true,
	}
	if len(ruleSets) > 0 {
		route["rule_set"] = ruleSets
	}

	cfg := map[string]any{
		"log": map[string]any{
			"level":     "info",
			"timestamp": true,
		},
		"experimental": map[string]any{
			"clash_api": map[string]any{
				"external_controller": fmt.Sprintf("127.0.0.1:%d", clashPort),
				"secret":              secret,
				"default_mode":        "rule",
			},
		},
		"inbounds":  inbounds,
		"outbounds": outbounds,
		"route":     route,
	}

	return json.MarshalIndent(cfg, "", "  ")
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
