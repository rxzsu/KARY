package core

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestEnsureRuleSetCachesAndRevalidates(t *testing.T) {
	var conditional int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"v1"` {
			atomic.AddInt32(&conditional, 1)
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("Last-Modified", "Wed, 01 Jan 2025 00:00:00 GMT")
		_, _ = w.Write([]byte("fake rule set payload"))
	}))
	defer srv.Close()

	dir := t.TempDir()
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{}}

	path, err := ensureRuleSet(client, dir, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "fake rule set payload" {
		t.Fatalf("cached payload = %q", data)
	}

	path2, err := ensureRuleSet(client, dir, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if path2 != path {
		t.Fatalf("cache path changed: %s -> %s", path, path2)
	}
	if atomic.LoadInt32(&conditional) != 1 {
		t.Fatal("revalidation did not send If-None-Match")
	}

	srv.Close()
	path3, err := ensureRuleSet(client, dir, srv.URL)
	if err != nil {
		t.Fatalf("offline fallback: %v", err)
	}
	if path3 != path {
		t.Fatalf("offline path changed: %s", path3)
	}
	if _, err := os.Stat(filepath.Join(dir, "rulesets")); err != nil {
		t.Fatalf("rulesets dir missing: %v", err)
	}
	if strings.HasSuffix(path, ".tmp") {
		t.Fatalf("temporary file left behind: %s", path)
	}
}
