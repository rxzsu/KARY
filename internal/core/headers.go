package core

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
)

// SubMeta is the provider-reported subscription info carried in HTTP headers.
type SubMeta struct {
	Title          string `json:"title"`
	Used           int64  `json:"used"`
	Total          int64  `json:"total"`
	Expire         int64  `json:"expire"`
	UpdateInterval int    `json:"updateInterval"`
	WebPage        string `json:"webPage"`
	SupportURL     string `json:"supportUrl"`
	Announce       string `json:"announce"`
	Description    string `json:"description"`
}

// ParseHeaders extracts subscription metadata (Marzban, Remnawave, 3x-ui style).
func ParseHeaders(h http.Header) SubMeta {
	if h == nil {
		return SubMeta{}
	}
	meta := SubMeta{
		Title:       decodeHeaderTitle(headerValue(h, "profile-title")),
		WebPage:     headerValue(h, "profile-web-page-url"),
		SupportURL:  headerValue(h, "support-url"),
		Announce:    headerValue(h, "announce"),
		Description: decodeHeaderTitle(headerValue(h, "profile-description")),
	}
	if meta.Description == "" {
		meta.Description = decodeHeaderTitle(meta.Announce)
	}
	if v := headerValue(h, "profile-update-interval"); v != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			meta.UpdateInterval = n
		}
	}
	if v := headerValue(h, "subscription-userinfo"); v != "" {
		up, down, total, expire := parseUserinfo(v)
		meta.Used = up + down
		meta.Total = total
		meta.Expire = expire
	}
	return meta
}

// parseUserinfo parses "upload=1; download=2; total=3; expire=4".
func parseUserinfo(s string) (upload, download, total, expire int64) {
	for _, part := range strings.Split(s, ";") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "upload":
			upload = n
		case "download":
			download = n
		case "total":
			total = n
		case "expire":
			expire = n
		}
	}
	return
}

func headerValue(h http.Header, key string) string {
	if v := h.Get(key); v != "" {
		return v
	}
	// headers are case-insensitive in Go, but some proxies double-encode names
	for k, vals := range h {
		if strings.EqualFold(k, key) && len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}

func decodeHeaderTitle(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if strings.HasPrefix(v, "base64:") {
		if b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(v, "base64:")); err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return v
}
