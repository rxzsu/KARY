package core

import (
	"encoding/json"
	"fmt"
)

// BuildConfig renders a sing-box config for the given nodes.
// Traffic is routed through a selector group so the UI can switch nodes live.
func BuildConfig(nodes []Node, rules []RouteRule, activeTag string, mixedPort, clashPort int, secret string) ([]byte, error) {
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
	userRules, finalTarget := SingBoxRules(rules)
	routeRules = append(routeRules, userRules...)
	routeRules = append(routeRules, map[string]any{"ip_is_private": true, "outbound": "direct"})

	if finalTarget == "" || !contains(tags, finalTarget) && finalTarget != "direct" && finalTarget != "block" && finalTarget != "proxy" {
		finalTarget = "proxy"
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
		"inbounds": []map[string]any{
			{
				"type":        "mixed",
				"tag":         "mixed-in",
				"listen":      "127.0.0.1",
				"listen_port": mixedPort,
			},
		},
		"outbounds": outbounds,
		"route": map[string]any{
			"rules":                 routeRules,
			"final":                 finalTarget,
			"auto_detect_interface": true,
		},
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
