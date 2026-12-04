package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type ruleSetMeta struct {
	ETag         string `json:"etag"`
	LastModified string `json:"lastModified"`
}

func ruleSetCachePaths(dir, rawURL string) (string, string) {
	sum := sha256.Sum256([]byte(rawURL))
	name := hex.EncodeToString(sum[:8])
	base := filepath.Join(dir, "rulesets", name)
	return base + ".srs", base + ".meta"
}

// ensureRuleSet keeps a local copy of a remote rule-set and revalidates it with
// ETag/Last-Modified. When the network fails, the last good copy is reused.
func ensureRuleSet(client *http.Client, dir, rawURL string) (string, error) {
	path, metaPath := ruleSetCachePaths(dir, rawURL)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}

	var meta ruleSetMeta
	if b, err := os.ReadFile(metaPath); err == nil {
		_ = json.Unmarshal(b, &meta)
	}

	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	if meta.ETag != "" {
		req.Header.Set("If-None-Match", meta.ETag)
	}
	if meta.LastModified != "" {
		req.Header.Set("If-Modified-Since", meta.LastModified)
	}

	resp, err := client.Do(req)
	if err != nil {
		if _, statErr := os.Stat(path); statErr == nil {
			return path, nil
		}
		return "", err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNotModified:
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	case http.StatusOK:
		tmp := path + ".tmp"
		f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return "", err
		}
		if _, err := copyResponse(f, resp); err != nil {
			_ = f.Close()
			_ = os.Remove(tmp)
			return "", err
		}
		if err := f.Close(); err != nil {
			_ = os.Remove(tmp)
			return "", err
		}
		if err := os.Rename(tmp, path); err != nil {
			return "", err
		}
		meta = ruleSetMeta{ETag: resp.Header.Get("ETag"), LastModified: resp.Header.Get("Last-Modified")}
		if b, err := json.Marshal(meta); err == nil {
			_ = os.WriteFile(metaPath, b, 0o644)
		}
		return path, nil
	}

	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	return "", fmt.Errorf("rule-set %s: %s", rawURL, resp.Status)
}

func copyResponse(dst *os.File, resp *http.Response) (int64, error) {
	buf := make([]byte, 64*1024)
	var total int64
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			w, werr := dst.Write(buf[:n])
			total += int64(w)
			if werr != nil {
				return total, werr
			}
		}
		if err != nil {
			if err == io.EOF {
				return total, nil
			}
			return total, err
		}
	}
}

func newRuleSetClient() *http.Client {
	return &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{}}
}
