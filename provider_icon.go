package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/nsvl/kary/internal/core"
)

const maxProviderIconBytes = 512 << 10
const maxProviderPageBytes = 1 << 20

var (
	iconLinkTagRE = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	iconAttrRE    = regexp.MustCompile(`(?is)([a-z_:][-a-z0-9_:]*)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	headerIconRE  = regexp.MustCompile(`(?i)<([^>]+)>\s*;\s*rel\s*=\s*"?[^,;]*icon[^,;]*"?`)
)

// GetProviderLogo loads a provider's own favicon and returns it as a data URI.
// The subscription URL may contain a private key, so it is only used for a
// direct request to that provider and is never logged or sent to an icon proxy.
func (s *CoreService) GetProviderLogo(profileID string) string {
	if s == nil || s.mgr == nil {
		return ""
	}
	var profile *core.Profile
	for _, candidate := range s.mgr.Profiles() {
		if candidate.ID == profileID {
			copy := candidate
			profile = &copy
			break
		}
	}
	if profile == nil {
		return ""
	}

	cacheDigest := sha256.Sum256([]byte(profile.ID + "\x00" + profile.WebPage + "\x00" + profile.SubURL))
	cacheKey := hex.EncodeToString(cacheDigest[:])
	if cached, ok := s.providerLogoCache.Load(cacheKey); ok {
		return cached.(string)
	}

	client := &http.Client{Timeout: 6 * time.Second}
	logo := providerIconFromURLs(client, profile.WebPage, profile.SubURL)
	if logo != "" {
		s.providerLogoCache.Store(cacheKey, logo)
	}
	return logo
}

func providerIconFromURLs(client *http.Client, urls ...string) string {
	if client == nil {
		client = &http.Client{Timeout: 6 * time.Second}
	}
	seenPages := make(map[string]bool)
	seenIcons := make(map[string]bool)
	for _, raw := range urls {
		pageURL, err := safeProviderURL(raw)
		if err != nil || seenPages[pageURL.String()] {
			continue
		}
		seenPages[pageURL.String()] = true

		body, contentType, links, err := fetchProviderResource(client, pageURL.String(), maxProviderPageBytes)
		if err != nil {
			continue
		}
		if dataURI := providerImageDataURI(body, contentType); dataURI != "" {
			return dataURI
		}

		candidates := providerIconLinks(body, links, pageURL)
		originIcon := *pageURL
		originIcon.Path = "/favicon.ico"
		originIcon.RawPath = ""
		originIcon.RawQuery = ""
		originIcon.Fragment = ""
		candidates = append(candidates, originIcon.String())
		for _, iconURL := range candidates {
			resolved, resolveErr := safeProviderURL(iconURL)
			if resolveErr != nil || seenIcons[resolved.String()] {
				continue
			}
			seenIcons[resolved.String()] = true
			iconBody, iconType, _, fetchErr := fetchProviderResource(client, resolved.String(), maxProviderIconBytes)
			if fetchErr != nil {
				continue
			}
			if dataURI := providerImageDataURI(iconBody, iconType); dataURI != "" {
				return dataURI
			}
		}
	}
	return ""
}

func safeProviderURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("invalid provider URL")
	}
	return u, nil
}

func fetchProviderResource(client *http.Client, rawURL string, maxBytes int64) ([]byte, string, string, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", "", err
	}
	req.Header.Set("User-Agent", "KARY provider icon")
	req.Header.Set("Accept", "text/html,image/avif,image/webp,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.1")
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, "", "", fmt.Errorf("provider returned %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, "", "", err
	}
	if int64(len(body)) > maxBytes {
		return nil, "", "", fmt.Errorf("provider response too large")
	}
	return body, resp.Header.Get("Content-Type"), resp.Header.Get("Link"), nil
}

func providerIconLinks(body []byte, linkHeader string, pageURL *url.URL) []string {
	var links []string
	for _, match := range headerIconRE.FindAllStringSubmatch(linkHeader, -1) {
		if len(match) > 1 {
			links = append(links, strings.TrimSpace(match[1]))
		}
	}
	for _, tag := range iconLinkTagRE.FindAll(body, -1) {
		attrs := make(map[string]string)
		for _, match := range iconAttrRE.FindAllSubmatch(tag, -1) {
			if len(match) < 5 {
				continue
			}
			value := match[2]
			if value == nil {
				value = match[3]
			}
			if value == nil {
				value = match[4]
			}
			attrs[strings.ToLower(string(match[1]))] = string(value)
		}
		rel := strings.ToLower(attrs["rel"])
		if !strings.Contains(rel, "icon") {
			continue
		}
		href := strings.TrimSpace(attrs["href"])
		if href == "" {
			continue
		}
		parsed, err := url.Parse(href)
		if err != nil || (parsed.Scheme != "" && parsed.Scheme != "http" && parsed.Scheme != "https") {
			continue
		}
		links = append(links, pageURL.ResolveReference(parsed).String())
	}
	return links
}

func providerImageDataURI(data []byte, contentType string) string {
	if len(data) == 0 || len(data) > maxProviderIconBytes {
		return ""
	}
	contentType = strings.ToLower(strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0]))
	if len(data) >= 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n" {
		contentType = "image/png"
	} else if len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
		contentType = "image/jpeg"
	} else if len(data) >= 6 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a") {
		contentType = "image/gif"
	} else if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		contentType = "image/webp"
	} else if len(data) >= 4 && data[0] == 0 && data[1] == 0 && data[2] == 1 && data[3] == 0 {
		contentType = "image/x-icon"
	} else if contentType == "image/svg+xml" {
		if !strings.Contains(strings.ToLower(string(data)), "<svg") {
			return ""
		}
	} else {
		return ""
	}
	return "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(data)
}
