package core

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ParseResponse detects the subscription format (Xray JSON or share links)
// and returns nodes together with provider metadata from HTTP headers.
func ParseResponse(body []byte, h http.Header, ageKey string) ([]Node, []RouteRule, SubMeta, error) {
	meta := ParseHeaders(h)

	if IsAgeEncrypted(body) {
		plain, err := DecryptAgeSubscription(body, ageKey)
		if err != nil {
			return nil, nil, meta, err
		}
		body = plain
	}
	meta = mergeSubMeta(meta, parseBodyMeta(body))

	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		if nodes, err := ParseXrayJSON(trimmed); err == nil {
			return nodes, nil, meta, nil
		}
	}
	if LooksLikeClashYAML(body) {
		if nodes, rules, err := ParseClashYAML(body); err == nil {
			return nodes, rules, meta, nil
		}
	}
	nodes, err := ParseSubscription(body)
	return nodes, nil, meta, err
}

func mergeSubMeta(primary, fallback SubMeta) SubMeta {
	if primary.Title == "" {
		primary.Title = fallback.Title
	}
	if primary.Used == 0 {
		primary.Used = fallback.Used
	}
	if primary.Total == 0 {
		primary.Total = fallback.Total
	}
	if primary.Expire == 0 {
		primary.Expire = fallback.Expire
	}
	if primary.UpdateInterval == 0 {
		primary.UpdateInterval = fallback.UpdateInterval
	}
	if primary.WebPage == "" {
		primary.WebPage = fallback.WebPage
	}
	if primary.SupportURL == "" {
		primary.SupportURL = fallback.SupportURL
	}
	if primary.Announce == "" {
		primary.Announce = fallback.Announce
	}
	if primary.Description == "" {
		primary.Description = fallback.Description
	}
	if primary.Description == "" {
		primary.Description = primary.Announce
	}
	return primary
}

func parseBodyMeta(body []byte) SubMeta {
	text := string(body)
	if decoded, ok := decodeBase64Text(text); ok && looksLikeLinks(decoded) {
		text = decoded
	}

	var meta SubMeta
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(strings.TrimSpace(strings.TrimPrefix(line, "#")), ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "profile-title":
			meta.Title = decodeHeaderTitle(value)
		case "profile-description":
			meta.Description = decodeHeaderTitle(value)
		case "announce":
			meta.Announce = decodeHeaderTitle(value)
		case "profile-web-page-url":
			meta.WebPage = value
		case "support-url":
			meta.SupportURL = value
		case "profile-update-interval":
			meta.UpdateInterval, _ = strconv.Atoi(value)
		case "subscription-userinfo":
			up, down, total, expire := parseUserinfo(value)
			meta.Used, meta.Total, meta.Expire = up+down, total, expire
		}
	}
	if meta.Description == "" {
		meta.Description = meta.Announce
	}
	return meta
}

// ParseSubscription accepts a raw subscription body (plain list of links or base64)
// and converts it into sing-box outbound nodes.
func ParseSubscription(body []byte) ([]Node, error) {
	text := strings.TrimSpace(string(body))
	if decoded, ok := decodeBase64Text(text); ok && looksLikeLinks(decoded) {
		text = decoded
	}
	return ParseLinks(text)
}

// ParseLinks converts newline separated share links into nodes.
func ParseLinks(text string) ([]Node, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	nodes := make([]Node, 0, len(lines))
	seen := map[string]int{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		var (
			out  map[string]any
			name string
			typ  string
			host string
			port int
			err  error
		)

		switch {
		case strings.HasPrefix(line, "vless://"):
			out, name, typ, host, port, err = parseVLESS(line)
		case strings.HasPrefix(line, "vmess://"):
			out, name, typ, host, port, err = parseVMess(line)
		case strings.HasPrefix(line, "trojan://"):
			out, name, typ, host, port, err = parseTrojan(line)
		case strings.HasPrefix(line, "ss://"):
			out, name, typ, host, port, err = parseShadowsocks(line)
		case strings.HasPrefix(line, "hysteria2://"), strings.HasPrefix(line, "hy2://"):
			out, name, typ, host, port, err = parseHysteria2(line)
		default:
			continue
		}
		if err != nil || out == nil {
			continue
		}

		if name == "" {
			name = fmt.Sprintf("%s:%d", host, port)
		}
		base := slug(name)
		if base == "" {
			base = typ
		}
		if n, ok := seen[base]; ok {
			seen[base] = n + 1
			base = fmt.Sprintf("%s-%d", base, n+1)
		} else {
			seen[base] = 1
		}

		out["tag"] = base
		nodes = append(nodes, Node{
			Tag:      base,
			Name:     name,
			Type:     typ,
			Host:     host,
			Port:     port,
			Raw:      line,
			Outbound: out,
			Delay:    -1,
		})
	}

	if len(nodes) == 0 {
		return nil, fmt.Errorf("в подписке не найдено ни одного узла")
	}
	return nodes, nil
}

func parseVLESS(line string) (map[string]any, string, string, string, int, error) {
	u, err := url.Parse(line)
	if err != nil {
		return nil, "", "", "", 0, err
	}
	q := u.Query()
	port := portOf(u)
	host := u.Hostname()
	if host == "" || port == 0 {
		return nil, "", "", "", 0, fmt.Errorf("bad vless link")
	}

	out := map[string]any{
		"type":        "vless",
		"server":      host,
		"server_port": port,
		"uuid":        u.User.Username(),
	}
	if flow := q.Get("flow"); flow != "" {
		out["flow"] = flow
	}
	if pkt := q.Get("packetEncoding"); pkt != "" {
		out["packet_encoding"] = pkt
	}
	if tls := buildTLS(q); tls != nil {
		out["tls"] = tls
	}
	if tr := buildTransport(q); tr != nil {
		out["transport"] = tr
	}
	return out, fragmentName(u), "vless", host, port, nil
}

func parseVMess(line string) (map[string]any, string, string, string, int, error) {
	raw := strings.TrimPrefix(line, "vmess://")
	if i := strings.IndexByte(raw, '#'); i >= 0 {
		raw = raw[:i]
	}
	decoded, ok := decodeBase64Text(raw)
	if !ok {
		return nil, "", "", "", 0, fmt.Errorf("bad vmess payload")
	}
	var v struct {
		PS   string `json:"ps"`
		Add  string `json:"add"`
		Port any    `json:"port"`
		ID   string `json:"id"`
		Aid  any    `json:"aid"`
		Scy  string `json:"scy"`
		Net  string `json:"net"`
		Type string `json:"type"`
		Host string `json:"host"`
		Path string `json:"path"`
		TLS  string `json:"tls"`
		SNI  string `json:"sni"`
		ALPN string `json:"alpn"`
		FP   string `json:"fp"`
	}
	if err := json.Unmarshal([]byte(decoded), &v); err != nil {
		return nil, "", "", "", 0, err
	}
	port := toInt(v.Port)
	if v.Add == "" || port == 0 {
		return nil, "", "", "", 0, fmt.Errorf("bad vmess fields")
	}
	security := v.Scy
	if security == "" {
		security = "auto"
	}
	out := map[string]any{
		"type":        "vmess",
		"server":      v.Add,
		"server_port": port,
		"uuid":        v.ID,
		"security":    security,
		"alter_id":    toInt(v.Aid),
	}

	if v.TLS == "tls" || v.TLS == "reality" {
		sni := v.SNI
		if sni == "" {
			sni = v.Host
		}
		tls := map[string]any{"enabled": true}
		if sni != "" {
			tls["server_name"] = sni
		}
		if v.ALPN != "" {
			tls["alpn"] = strings.Split(v.ALPN, ",")
		}
		if v.FP != "" {
			tls["utls"] = map[string]any{"enabled": true, "fingerprint": v.FP}
		}
		out["tls"] = tls
	}

	switch v.Net {
	case "ws":
		tr := map[string]any{"type": "ws", "path": defaultStr(v.Path, "/")}
		if v.Host != "" {
			tr["headers"] = map[string]any{"Host": v.Host}
		}
		out["transport"] = tr
	case "grpc":
		out["transport"] = map[string]any{"type": "grpc", "service_name": defaultStr(v.Path, v.Type)}
	case "h2", "http":
		tr := map[string]any{"type": "http", "path": defaultStr(v.Path, "/")}
		if v.Host != "" {
			tr["host"] = []string{v.Host}
		}
		out["transport"] = tr
	}

	return out, v.PS, "vmess", v.Add, port, nil
}

func parseTrojan(line string) (map[string]any, string, string, string, int, error) {
	u, err := url.Parse(line)
	if err != nil {
		return nil, "", "", "", 0, err
	}
	q := u.Query()
	port := portOf(u)
	host := u.Hostname()
	if host == "" || port == 0 {
		return nil, "", "", "", 0, fmt.Errorf("bad trojan link")
	}
	out := map[string]any{
		"type":        "trojan",
		"server":      host,
		"server_port": port,
		"password":    u.User.Username(),
	}
	tls := map[string]any{"enabled": true}
	if sni := q.Get("sni"); sni != "" {
		tls["server_name"] = sni
	}
	if isTrue(q.Get("allowInsecure")) || isTrue(q.Get("insecure")) {
		tls["insecure"] = true
	}
	if fp := q.Get("fp"); fp != "" {
		tls["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
	}
	out["tls"] = tls
	if tr := buildTransport(q); tr != nil {
		out["transport"] = tr
	}
	return out, fragmentName(u), "trojan", host, port, nil
}

func parseShadowsocks(line string) (map[string]any, string, string, string, int, error) {
	raw := strings.TrimPrefix(line, "ss://")
	name := ""
	if i := strings.IndexByte(raw, '#'); i >= 0 {
		name, _ = url.PathUnescape(raw[i+1:])
		raw = raw[:i]
	}
	query := ""
	if i := strings.IndexByte(raw, '?'); i >= 0 {
		query = raw[i+1:]
		raw = raw[:i]
	}

	var userinfo, hostport string
	if i := strings.LastIndex(raw, "@"); i >= 0 {
		userinfo, hostport = raw[:i], raw[i+1:]
		if decoded, ok := decodeBase64Text(userinfo); ok && strings.Contains(decoded, ":") {
			userinfo = decoded
		}
	} else {
		decoded, ok := decodeBase64Text(raw)
		if !ok {
			return nil, "", "", "", 0, fmt.Errorf("bad ss payload")
		}
		i := strings.LastIndex(decoded, "@")
		if i < 0 {
			return nil, "", "", "", 0, fmt.Errorf("bad ss payload")
		}
		userinfo, hostport = decoded[:i], decoded[i+1:]
	}

	method, password, ok := strings.Cut(userinfo, ":")
	if !ok {
		return nil, "", "", "", 0, fmt.Errorf("bad ss credentials")
	}
	host, portStr, ok := strings.Cut(hostport, ":")
	if !ok {
		return nil, "", "", "", 0, fmt.Errorf("bad ss address")
	}
	port, err := strconv.Atoi(strings.TrimSpace(portStr))
	if err != nil || port == 0 {
		return nil, "", "", "", 0, fmt.Errorf("bad ss port")
	}

	out := map[string]any{
		"type":        "shadowsocks",
		"server":      host,
		"server_port": port,
		"method":      method,
		"password":    password,
	}
	if q, err := url.ParseQuery(query); err == nil {
		if plugin := q.Get("plugin"); plugin != "" {
			parts := strings.Split(plugin, ";")
			p := map[string]any{"type": parts[0]}
			for _, opt := range parts[1:] {
				k, v, _ := strings.Cut(opt, "=")
				if k != "" {
					p[k] = v
				}
			}
			out["plugin"] = p
		}
	}
	return out, name, "shadowsocks", host, port, nil
}

func parseHysteria2(line string) (map[string]any, string, string, string, int, error) {
	u, err := url.Parse(line)
	if err != nil {
		return nil, "", "", "", 0, err
	}
	q := u.Query()
	port := portOf(u)
	host := u.Hostname()
	if host == "" || port == 0 {
		return nil, "", "", "", 0, fmt.Errorf("bad hy2 link")
	}
	out := map[string]any{
		"type":        "hysteria2",
		"server":      host,
		"server_port": port,
		"password":    u.User.Username(),
	}
	tls := map[string]any{"enabled": true}
	if sni := q.Get("sni"); sni != "" {
		tls["server_name"] = sni
	}
	if isTrue(q.Get("insecure")) || isTrue(q.Get("allowInsecure")) {
		tls["insecure"] = true
	}
	out["tls"] = tls
	if obfs := q.Get("obfs"); obfs != "" {
		out["obfs"] = map[string]any{"type": obfs, "password": q.Get("obfs-password")}
	}
	return out, fragmentName(u), "hysteria2", host, port, nil
}

func buildTLS(q url.Values) map[string]any {
	security := strings.ToLower(q.Get("security"))
	switch security {
	case "tls", "xtls":
		tls := map[string]any{"enabled": true}
		if sni := q.Get("sni"); sni != "" {
			tls["server_name"] = sni
		} else if host := q.Get("host"); host != "" {
			tls["server_name"] = host
		}
		if isTrue(q.Get("allowInsecure")) || isTrue(q.Get("insecure")) {
			tls["insecure"] = true
		}
		if alpn := q.Get("alpn"); alpn != "" {
			tls["alpn"] = strings.Split(alpn, ",")
		}
		if fp := q.Get("fp"); fp != "" {
			tls["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
		}
		return tls
	case "reality":
		tls := map[string]any{"enabled": true}
		if sni := q.Get("sni"); sni != "" {
			tls["server_name"] = sni
		}
		fp := q.Get("fp")
		if fp == "" {
			fp = "chrome"
		}
		tls["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
		reality := map[string]any{"enabled": true}
		if pbk := q.Get("pbk"); pbk != "" {
			reality["public_key"] = pbk
		}
		if sid := q.Get("sid"); sid != "" {
			reality["short_id"] = sid
		}
		tls["reality"] = reality
		return tls
	default:
		return nil
	}
}

func buildTransport(q url.Values) map[string]any {
	switch strings.ToLower(q.Get("type")) {
	case "ws":
		tr := map[string]any{"type": "ws", "path": defaultStr(q.Get("path"), "/")}
		if host := q.Get("host"); host != "" {
			tr["headers"] = map[string]any{"Host": host}
		}
		if ed := q.Get("ed"); ed != "" {
			tr["max_early_data"] = toInt(ed)
			if eh := q.Get("eh"); eh != "" {
				tr["early_data_header_name"] = eh
			}
		}
		return tr
	case "grpc":
		return map[string]any{"type": "grpc", "service_name": q.Get("serviceName")}
	case "http", "h2":
		tr := map[string]any{"type": "http", "path": defaultStr(q.Get("path"), "/")}
		if host := q.Get("host"); host != "" {
			tr["host"] = strings.Split(host, ",")
		}
		return tr
	case "httpupgrade":
		tr := map[string]any{"type": "httpupgrade", "path": defaultStr(q.Get("path"), "/")}
		if host := q.Get("host"); host != "" {
			tr["host"] = host
		}
		return tr
	default:
		return nil
	}
}

func decodeBase64Text(s string) (string, bool) {
	s = strings.TrimSpace(s)
	s = strings.NewReplacer("\n", "", "\r", "", " ", "").Replace(s)
	if s == "" {
		return "", false
	}
	encodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}
	for _, enc := range encodings {
		if b, err := enc.DecodeString(s); err == nil && len(b) > 0 {
			return string(b), true
		}
	}
	// tolerate missing padding
	if pad := len(s) % 4; pad != 0 {
		s += strings.Repeat("=", 4-pad)
		if b, err := base64.StdEncoding.DecodeString(s); err == nil {
			return string(b), true
		}
	}
	return "", false
}

func looksLikeLinks(s string) bool {
	for _, p := range []string{"vless://", "vmess://", "trojan://", "ss://", "hysteria2://", "hy2://"} {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

func fragmentName(u *url.URL) string {
	if u.Fragment == "" {
		return ""
	}
	name, err := url.PathUnescape(u.Fragment)
	if err != nil {
		return u.Fragment
	}
	return strings.TrimSpace(name)
}

func portOf(u *url.URL) int {
	p, err := strconv.Atoi(u.Port())
	if err != nil {
		return 0
	}
	return p
}

func toInt(v any) int {
	switch t := v.(type) {
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(t))
		return n
	case float64:
		return int(t)
	case int:
		return t
	case json.Number:
		n, _ := t.Int64()
		return int(n)
	default:
		return 0
	}
}

func isTrue(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "1" || s == "true" || s == "yes"
}

func defaultStr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= 'а' && r <= 'я':
			b.WriteRune(r)
		case r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ' || r == '.':
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

// Hydrate rebuilds outbound objects for nodes restored from disk.
func Hydrate(nodes []Node) []Node {
	for i := range nodes {
		// Latency from a previous run is never trustworthy.
		nodes[i].Delay = -1
		if nodes[i].Outbound != nil || nodes[i].Raw == "" {
			continue
		}
		parsed, err := ParseLinks(nodes[i].Raw)
		if err != nil || len(parsed) == 0 {
			continue
		}
		nodes[i].Outbound = parsed[0].Outbound
	}
	return nodes
}
