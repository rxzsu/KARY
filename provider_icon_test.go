package main

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProviderIconFromSubscriptionPage(t *testing.T) {
	icon, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/l1sAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/private-subscription-page":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><head><link rel="icon" href="/assets/provider.png"></head></html>`))
		case "/assets/provider.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(icon)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	got := providerIconFromURLs(server.Client(), server.URL+"/private-subscription-page")
	want := "data:image/png;base64," + base64.StdEncoding.EncodeToString(icon)
	if got != want {
		t.Fatalf("icon data URI did not match fetched site icon: got prefix %q", got[:min(len(got), 30)])
	}
}

func TestProviderIconRejectsNonImageAndInvalidURLs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("not an icon"))
	}))
	defer server.Close()

	if got := providerIconFromURLs(server.Client(), "file:///etc/passwd", server.URL); got != "" {
		t.Fatalf("expected no icon for invalid URL and non-image response, got %q", got[:min(len(got), 30)])
	}
}
