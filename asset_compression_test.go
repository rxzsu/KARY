package main

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestPreferredAssetEncodings(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   []string
	}{
		{name: "brotli first", header: "br, gzip", want: []string{"br", "gzip"}},
		{name: "quality ordering", header: "br;q=0.4, gzip;q=0.8", want: []string{"gzip", "br"}},
		{name: "respect zero quality", header: "br;q=0, gzip", want: []string{"gzip"}},
		{name: "wildcard", header: "*;q=0.5", want: []string{"br", "gzip"}},
		{name: "none accepted", header: "br;q=0, gzip;q=0", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := preferredAssetEncodings(tt.header)
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Fatalf("encodings = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCompressedAssetMiddlewareNegotiatesAndFallsBack(t *testing.T) {
	assets := fstest.MapFS{
		"frontend/dist/assets/app.js.br":    &fstest.MapFile{Data: []byte("br-payload")},
		"frontend/dist/assets/app.js.gz":    &fstest.MapFile{Data: []byte("gzip-payload")},
		"frontend/dist/index.html.br":       &fstest.MapFile{Data: []byte("compressed-index")},
		"frontend/dist/assets/image.png.br": &fstest.MapFile{Data: []byte("not-compressed-by-plugin")},
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("raw"))
	})
	handler := compressedAssetMiddleware(assets)(next)

	tests := []struct {
		name       string
		path       string
		accept     string
		wantStatus int
		wantType   string
		wantBody   string
		wantCE     string
	}{
		{name: "brotli", path: "/assets/app.js", accept: "br, gzip", wantStatus: http.StatusOK, wantType: "text/javascript; charset=utf-8", wantBody: "br-payload", wantCE: "br"},
		{name: "gzip", path: "/assets/app.js", accept: "br;q=0, gzip", wantStatus: http.StatusOK, wantType: "text/javascript; charset=utf-8", wantBody: "gzip-payload", wantCE: "gzip"},
		{name: "spa entry", path: "/servers", accept: "br", wantStatus: http.StatusOK, wantType: "text/html; charset=utf-8", wantBody: "compressed-index", wantCE: "br"},
		{name: "unsupported asset", path: "/assets/image.png", accept: "br", wantStatus: http.StatusAccepted, wantBody: "raw"},
		{name: "encoding not accepted", path: "/assets/app.js", accept: "identity", wantStatus: http.StatusAccepted, wantBody: "raw"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.Header.Set("Accept", "text/html")
			req.Header.Set("Accept-Encoding", tt.accept)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Fatalf("body = %q, want %q", got, tt.wantBody)
			}
			if tt.wantCE != "" && rec.Header().Get("Content-Encoding") != tt.wantCE {
				t.Fatalf("content-encoding = %q, want %q", rec.Header().Get("Content-Encoding"), tt.wantCE)
			}
			if tt.wantType != "" && rec.Header().Get("Content-Type") != tt.wantType {
				t.Fatalf("content-type = %q, want %q", rec.Header().Get("Content-Type"), tt.wantType)
			}
			if tt.wantCE != "" && rec.Header().Get("Vary") != "Accept-Encoding" {
				t.Fatalf("vary = %q, want Accept-Encoding", rec.Header().Get("Vary"))
			}
		})
	}
}

func TestCompressedAssetMiddlewareDoesNotServeUnsupportedEncoding(t *testing.T) {
	assets := fstest.MapFS{"frontend/dist/assets/app.js.br": &fstest.MapFile{Data: []byte("br-only")}}
	handler := compressedAssetMiddleware(fs.FS(assets))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("raw"))
	}))
	req := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	req.Header.Set("Accept-Encoding", "gzip, br;q=0")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if got := rec.Body.String(); got != "raw" {
		t.Fatalf("body = %q, want raw fallback", got)
	}
}
