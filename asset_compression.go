package main

import (
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func compressedAssetMiddleware(assets fs.FS) application.Middleware {
	if dist, err := fs.Sub(assets, "frontend/dist"); err == nil {
		assets = dist
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if (r.Method != http.MethodGet && r.Method != http.MethodHead) || r.Header.Get("Range") != "" {
				next.ServeHTTP(w, r)
				return
			}

			encodings := preferredAssetEncodings(r.Header.Get("Accept-Encoding"))
			if len(encodings) == 0 {
				next.ServeHTTP(w, r)
				return
			}

			assetPath := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
			if assetPath == "." || assetPath == "" {
				assetPath = "index.html"
			} else if path.Ext(assetPath) == "" && strings.Contains(r.Header.Get("Accept"), "text/html") && !strings.HasPrefix(assetPath, "wails/") {
				assetPath = "index.html"
			}
			if strings.HasPrefix(assetPath, "../") || !compressibleAssetPath(assetPath) {
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Vary", "Accept-Encoding")

			data, usedEncoding, err := readCompressedAsset(assets, assetPath, encodings)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			contentType := compressedAssetContentType(assetPath)
			if contentType == "" {
				contentType = "application/octet-stream"
			}
			w.Header().Set("Content-Type", contentType)
			w.Header().Set("Content-Encoding", usedEncoding)
			w.Header().Set("Content-Length", strconv.Itoa(len(data)))
			if assetPath == "index.html" {
				w.Header().Set("Cache-Control", "no-cache")
			} else {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			w.WriteHeader(http.StatusOK)
			if r.Method != http.MethodHead {
				_, _ = w.Write(data)
			}
		})
	}
}

// Go's MIME database can resolve JavaScript to different registered media
// types on Windows and Unix. Keep the served type stable across CI runners.
func compressedAssetContentType(name string) string {
	if strings.EqualFold(path.Ext(name), ".js") {
		return "text/javascript; charset=utf-8"
	}
	return mime.TypeByExtension(path.Ext(name))
}

func compressibleAssetPath(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".css", ".html", ".js", ".json", ".svg", ".txt", ".wasm", ".xml":
		return true
	default:
		return false
	}
}

func preferredAssetEncodings(header string) []string {
	qualities := make(map[string]float64)
	wildcard, hasWildcard := 0.0, false
	for _, entry := range strings.Split(header, ",") {
		parts := strings.Split(strings.TrimSpace(entry), ";")
		name := strings.ToLower(strings.TrimSpace(parts[0]))
		if name == "" {
			continue
		}
		quality := 1.0
		for _, parameter := range parts[1:] {
			key, value, ok := strings.Cut(strings.TrimSpace(parameter), "=")
			if ok && strings.EqualFold(strings.TrimSpace(key), "q") {
				if parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err == nil && parsed >= 0 && parsed <= 1 {
					quality = parsed
				} else {
					quality = 0
				}
			}
		}
		if name == "*" {
			wildcard, hasWildcard = quality, true
		} else {
			qualities[name] = quality
		}
	}
	quality := func(encoding string) float64 {
		if value, ok := qualities[encoding]; ok {
			return value
		}
		if hasWildcard {
			return wildcard
		}
		return 0
	}
	br, gzip := quality("br"), quality("gzip")
	encodings := make([]string, 0, 2)
	if br > 0 {
		encodings = append(encodings, "br")
	}
	if gzip > 0 {
		encodings = append(encodings, "gzip")
	}
	if len(encodings) == 2 && gzip > br {
		return []string{"gzip", "br"}
	}
	return encodings
}

func readCompressedAsset(assets fs.FS, name string, encodings []string) ([]byte, string, error) {
	for _, encoding := range encodings {
		extension := ".br"
		if encoding == "gzip" {
			extension = ".gz"
		}
		file, err := assets.Open(name + extension)
		if err != nil {
			continue
		}
		data, readErr := io.ReadAll(file)
		closeErr := file.Close()
		if readErr != nil {
			return nil, "", readErr
		}
		if closeErr != nil {
			return nil, "", closeErr
		}
		return data, encoding, nil
	}
	return nil, "", fs.ErrNotExist
}
