package main

import (
	"bytes"
	"encoding/base64"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

func TestIsNewerVersion(t *testing.T) {
	tests := []struct {
		name      string
		latest    string
		current   string
		allowBeta bool
		wantNewer bool
	}{
		{"later stable date", "2026.12.06", "2026.12.05", false, true},
		{"earlier stable date", "2026.12.05", "2026.12.06", false, false},
		{"same stable version", "2026.12.06", "2026.12.06", false, false},
		{"stable supersedes same day beta", "2026.12.06", "2026.12.06-beta.43", false, true},
		{"beta disabled on same day", "2026.12.06-beta.44", "2026.12.06", false, false},
		{"beta enabled on same day", "2026.12.06-beta.44", "2026.12.06", true, true},
		{"higher beta sequence", "2026.12.06-beta.44", "2026.12.06-beta.43", true, true},
		{"lower beta sequence", "2026.12.06-beta.42", "2026.12.06-beta.43", true, false},
		{"same beta sequence", "2026.12.06-beta.43", "2026.12.06-beta.43", true, false},
		{"later beta date", "2026.12.06-beta.1", "2026.12.05-beta.99", true, true},
		{"later beta date blocked when disabled", "2026.12.06-beta.1", "2026.12.05", false, false},
		{"later stable supersedes beta", "2026.12.06", "2026.12.05-beta.99", false, true},
		{"v prefix accepted", "v2026.12.06", "2026.12.05", false, true},
		{"invalid date rejected", "2026.02.30", "2026.02.28", false, false},
		{"malformed beta rejected", "2026.12.06-beta.nope", "2026.12.05", true, false},
		{"semver major bump", "2.0.0", "1.9.9", false, true},
		{"semver minor bump", "1.2.0", "1.1.9", false, true},
		{"semver patch bump", "1.1.2", "1.1.1", false, true},
		{"semver earlier rejected", "1.1.0", "1.2.0", false, false},
		{"semver same rejected", "1.2.3", "1.2.3", false, false},
		{"semver stable supersedes same beta", "1.2.3", "1.2.3-beta.4", false, true},
		{"semver same beta not offered over stable", "1.2.3-beta.4", "1.2.3", true, false},
		{"semver next patch beta offered over stable", "1.2.4-beta.1", "1.2.3", true, true},
		{"semver higher beta sequence", "1.2.3-beta.5", "1.2.3-beta.4", true, true},
		{"semver beta blocked when disabled", "1.2.4-beta.1", "1.2.3", false, false},
		{"semver v prefix accepted", "v1.2.4", "1.2.3", false, true},
		{"semver supersedes legacy date", "1.0.0", "2026.12.07", false, true},
		{"semver beta supersedes legacy date when enabled", "1.0.0-beta.1", "2026.12.07", true, true},
		{"semver beta over legacy blocked when disabled", "1.0.0-beta.1", "2026.12.07", false, false},
		{"legacy date does not supersede semver", "2026.12.08", "1.0.0", false, false},
		{"invalid semver rejected", "1.2", "1.0.0", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isNewerVersion(tt.latest, tt.current, tt.allowBeta); got != tt.wantNewer {
				t.Fatalf("isNewerVersion(%q, %q, %t) = %t, want %t", tt.latest, tt.current, tt.allowBeta, got, tt.wantNewer)
			}
		})
	}
}

func TestParseConflictingProcesses(t *testing.T) {
	data := []byte("\"happd\",\"5156\",\"Console\",\"1\",\"12 345 K\"\n" +
		"\"zapret\",\"820\",\"Console\",\"1\",\"9 000 K\"\n" +
		"\"winws\",\"821\",\"Console\",\"1\",\"8 000 K\"\n" +
		"\"winws2X\",\"822\",\"Console\",\"1\",\"8 000 K\"\n" +
		"\"sing-box\",\"900\",\"Console\",\"1\",\"7 000 K\"\n" +
		"\"explorer.exe\",\"1000\",\"Console\",\"1\",\"70 000 K\"\n")

	got := parseConflictingProcesses(data, map[int]bool{900: true})
	want := []ConflictingProcess{{Name: "HAPP", Pid: 5156}, {Name: "Zapret", Pid: 820}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestKillConflictingProcessesProtectsOwnPID(t *testing.T) {
	s := newTestService(t)
	oldKill := killProcessByPID
	called := false
	killProcessByPID = func(pid int) error {
		called = true
		return nil
	}
	defer func() { killProcessByPID = oldKill }()

	errs := s.KillConflictingProcesses([]int{os.Getpid(), 0})
	if len(errs) != 2 {
		t.Fatalf("got %v, want two protection errors", errs)
	}
	if called {
		t.Fatal("protected PID was passed to killProcessByPID")
	}
}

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

func TestFetchSubscriptionRejectsBodyOverLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("x"), (8<<20)+1))
	}))
	defer srv.Close()
	if _, _, err := downloadSubscription(srv.URL, 0); err == nil || !strings.Contains(err.Error(), "8 МБ") {
		t.Fatalf("expected explicit subscription size error, got %v", err)
	}
}

func TestDownloadSubscriptionUsesProxyPort(t *testing.T) {
	var proxied bool
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxied = true
		// A forward proxy receives the absolute URL instead of a path.
		if r.URL.Host != "blocked.invalid" {
			t.Errorf("proxy got host %q, want blocked.invalid", r.URL.Host)
		}
		_, _ = w.Write([]byte("proxied body"))
	}))
	defer proxy.Close()

	port, err := strconv.Atoi(proxy.URL[strings.LastIndex(proxy.URL, ":")+1:])
	if err != nil {
		t.Fatal(err)
	}
	body, _, err := downloadSubscription("http://blocked.invalid/sub", port)
	if err != nil {
		t.Fatalf("download via proxy: %v", err)
	}
	if !proxied || string(body) != "proxied body" {
		t.Fatalf("proxy was not used: proxied=%t body=%q", proxied, body)
	}
}

func TestApplyUpdateRequiresVerifiedRelease(t *testing.T) {
	svc := newTestService(t)
	if err := svc.ApplyUpdate("https://example.com/setup.exe"); err == nil || !strings.Contains(err.Error(), "не подтверждено") {
		t.Fatalf("expected rejection of unverified update, got %v", err)
	}
}

func TestIsValidSHA256(t *testing.T) {
	for _, tc := range []struct {
		digest string
		valid  bool
	}{
		{strings.Repeat("a", 64), true},
		{strings.Repeat("A", 64), true},
		{strings.Repeat("a", 63), false},
		{strings.Repeat("g", 64), false},
		{"", false},
	} {
		if got := isValidSHA256(tc.digest); got != tc.valid {
			t.Errorf("isValidSHA256(%q) = %v, want %v", tc.digest, got, tc.valid)
		}
	}
}

func TestApplyUpdateRejectsHTTPSDowngradeRedirect(t *testing.T) {
	httpTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("installer")) }))
	defer httpTarget.Close()
	redirect := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, httpTarget.URL, http.StatusFound) }))
	defer redirect.Close()
	svc := newTestService(t)
	url := redirect.URL
	svc.latestUpdate = UpdateInfo{DownloadURL: url, SHA256: strings.Repeat("a", 64)}
	// Use an injected client factory for deterministic network behavior.
	old := updateHTTPClient
	updateHTTPClient = func(*CoreService) *http.Client { c := redirect.Client(); c.Timeout = 2 * time.Second; return c }
	defer func() { updateHTTPClient = old }()
	err := svc.ApplyUpdate(url)
	if err == nil || !strings.Contains(err.Error(), "должно использовать HTTPS") {
		t.Fatalf("expected HTTPS downgrade rejection, got %v", err)
	}
}

func b64(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func TestNotifyOnce(t *testing.T) {
	store := core.NewStore(t.TempDir())
	var notices []Notice
	mgr := core.NewManager(store, "", func(name string, data any) {
		if name == "core:notice" {
			if n, ok := data.(Notice); ok {
				notices = append(notices, n)
			}
		}
	})
	if err := mgr.Load(); err != nil {
		t.Fatal(err)
	}
	svc := NewCoreService(mgr)
	svc.notifyOnce("expire:p", "Заголовок", "Текст")
	svc.notifyOnce("expire:p", "Заголовок", "Текст")
	if len(notices) != 1 {
		t.Fatalf("notices = %d, want 1", len(notices))
	}
	if notices[0].Title != "Заголовок" {
		t.Fatalf("notice = %+v", notices[0])
	}
}

func TestExpectedUpdateSHA256(t *testing.T) {
	svc := &CoreService{}
	want := strings.Repeat("a", 64)
	svc.latestUpdate = UpdateInfo{DownloadURL: "https://example.com/setup.exe", SHA256: want}
	if got := svc.expectedSHA256("https://example.com/setup.exe"); got != want {
		t.Fatalf("digest = %q, want %q", got, want)
	}
	if got := svc.expectedSHA256("https://example.com/other.exe"); got != "" {
		t.Fatalf("digest for another URL = %q, want empty", got)
	}
	svc.latestUpdate.SHA256 = "short"
	if got := svc.expectedSHA256("https://example.com/setup.exe"); got != "" {
		t.Fatalf("invalid digest accepted: %q", got)
	}
}

func TestUpdateProgress(t *testing.T) {
	if got := updateProgress(50, 200); got.Percent != 25 {
		t.Fatalf("percent = %v, want 25", got.Percent)
	}
	if got := updateProgress(300, 200); got.Percent != 100 {
		t.Fatalf("clamped percent = %v, want 100", got.Percent)
	}
	if got := updateProgress(10, -1); got.Percent != -1 {
		t.Fatalf("unknown total percent = %v, want -1", got.Percent)
	}

	var events []UpdateProgress
	w := &updateProgressWriter{
		dst:   io.Discard,
		total: 100,
		last:  time.Now().Add(-time.Second),
		emit:  func(p UpdateProgress) { events = append(events, p) },
	}
	if _, err := w.Write(make([]byte, 40)); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Loaded != 40 || events[0].Percent != 40 {
		t.Fatalf("events = %+v, want one 40/100 event", events)
	}
}

func TestMeasureUpload(t *testing.T) {
	const size = 1 << 20
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		if len(body) != size {
			t.Errorf("uploaded %d bytes, want %d", len(body), size)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	mbps, err := measureUpload(srv.Client(), srv.URL, size, nil)
	if err != nil {
		t.Fatalf("measureUpload: %v", err)
	}
	if mbps <= 0 {
		t.Fatalf("upload speed = %v, want > 0", mbps)
	}
}

func TestMeasureJitterAndAverageJitter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Millisecond)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	reported := 0
	jitter, err := measureJitter(srv.Client(), srv.URL, 5, func(float64) { reported++ })
	if err != nil {
		t.Fatalf("measureJitter: %v", err)
	}
	if jitter < 0 {
		t.Fatalf("jitter = %v, want >= 0", jitter)
	}
	if reported != 1 {
		t.Fatalf("progress callbacks = %d, want 1", reported)
	}
	if got := averageJitter([]float64{10, 12, 11}); math.Abs(got-1.5) > 1e-9 {
		t.Fatalf("averageJitter = %v, want 1.5", got)
	}
	if got := averageJitter([]float64{10}); got != 0 {
		t.Fatalf("averageJitter with one sample = %v, want 0", got)
	}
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
