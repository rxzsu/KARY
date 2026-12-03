package main

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/age"
	"github.com/metacubex/age/armor"
	"github.com/nsvl/kary/internal/core"
)

const clashBody = `
proxies:
  - name: "NL"
    type: vless
    server: nl.example.com
    port: 443
    uuid: 11111111-2222-3333-4444-555555555555
    tls: true
    servername: cdn.example.com
proxy-groups:
  - name: Proxy
    type: select
    proxies: [NL]
rules:
  - DOMAIN-SUFFIX,google.com,Proxy
  - MATCH,Proxy
`

func newTestService(t *testing.T) *CoreService {
	t.Helper()
	store := core.NewStore(t.TempDir())
	mgr := core.NewManager(store, filepath.Join(t.TempDir(), "sing-box.exe"), nil)
	if err := mgr.Load(); err != nil {
		t.Fatal(err)
	}
	return NewCoreService(mgr)
}

func TestImportClashSubscription(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("profile-title", "base64:"+b64("Clash Provider"))
		w.Header().Set("profile-update-interval", "6")
		w.Header().Set("subscription-userinfo", "upload=1000; download=2000; total=100000; expire=1800000000")
		w.Header().Set("Content-Type", "text/yaml")
		_, _ = w.Write([]byte(clashBody))
	}))
	defer srv.Close()

	svc := newTestService(t)
	profile, err := svc.ImportSubscription(srv.URL, "", "")
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if profile.Name != "Clash Provider" {
		t.Errorf("name = %q", profile.Name)
	}
	if len(profile.Nodes) != 1 {
		t.Fatalf("nodes = %d", len(profile.Nodes))
	}
	if len(profile.Rules) != 2 {
		t.Fatalf("rules = %d", len(profile.Rules))
	}
	if profile.Total != 100000 || profile.Used != 3000 || profile.Expire != 1800000000 {
		t.Errorf("limits lost: %+v", profile)
	}
	if profile.UpdateInterval != 6 {
		t.Errorf("interval = %d", profile.UpdateInterval)
	}
}

func TestImportAgeSubscription(t *testing.T) {
	armored, secret := ageEncryptForTest(t, "vless://11111111-2222-3333-4444-555555555555@a.example.com:443?security=tls&sni=a.example.com#A")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(armored))
	}))
	defer srv.Close()

	svc := newTestService(t)
	if _, err := svc.ImportSubscription(srv.URL, "", ""); err == nil {
		t.Fatal("expected error without age key")
	}

	profile, err := svc.ImportSubscription(srv.URL, "", secret)
	if err != nil {
		t.Fatalf("import with key: %v", err)
	}
	if len(profile.Nodes) != 1 {
		t.Fatalf("nodes = %d", len(profile.Nodes))
	}
	if profile.AgeKey != secret {
		t.Errorf("age key not stored")
	}

	// refresh must work without re-entering the key
	if _, err := svc.RefreshProfile(profile.ID, ""); err != nil {
		t.Fatalf("refresh: %v", err)
	}
}

func TestAutoUpdateRefreshesDueProfile(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("profile-update-interval", "1")
		_, _ = w.Write([]byte(clashBody))
	}))
	defer srv.Close()

	svc := newTestService(t)
	p, err := svc.ImportSubscription(srv.URL, "", "")
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if p.UpdateInterval != 1 {
		t.Fatalf("interval = %d", p.UpdateInterval)
	}

	// Freshly imported profile must not be re-downloaded.
	svc.autoUpdatePass(time.Now())
	if got := hits.Load(); got != 1 {
		t.Fatalf("fresh profile fetched %d times", got)
	}

	// Simulate an interval that has elapsed since the last update.
	p.UpdatedAt = time.Now().Add(-2 * time.Hour).Unix()
	if err := svc.mgr.SaveProfile(p); err != nil {
		t.Fatal(err)
	}
	svc.autoUpdatePass(time.Now())

	if got := hits.Load(); got != 2 {
		t.Fatalf("due profile fetched %d times, want 2", got)
	}
	got := svc.mgr.Profiles()[0]
	if got.UpdatedAt <= p.UpdatedAt {
		t.Fatalf("updatedAt = %d, want > %d", got.UpdatedAt, p.UpdatedAt)
	}
}

func TestImportRejectsGarbage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html>not a subscription</html>"))
	}))
	defer srv.Close()

	svc := newTestService(t)
	if _, err := svc.ImportSubscription(srv.URL, "", ""); err == nil {
		t.Fatal("expected an error for non-subscription content")
	}
}

func TestImportSubscriptionRejectsBadScheme(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.ImportSubscription("ftp://example.com/sub", "", ""); err == nil {
		t.Fatal("expected scheme validation error")
	}
}

func b64(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func ageEncryptForTest(t *testing.T, plaintext string) (string, string) {
	t.Helper()
	id, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	aw := armor.NewWriter(&buf)
	w, err := age.Encrypt(aw, id.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(plaintext)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := aw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String(), id.String()
}
