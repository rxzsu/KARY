package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConnectionHealthLoopRetriesAndRecovers(t *testing.T) {
	var reachable atomic.Bool
	reachable.Store(true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/proxies/node-a/delay") {
			http.NotFound(w, r)
			return
		}
		if !reachable.Load() {
			http.Error(w, "unreachable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]int{"delay": 42})
	}))
	defer server.Close()
	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil {
		t.Fatal(err)
	}

	states := make(chan State, 8)
	m := NewManager(NewStore(t.TempDir()), "", func(name string, data any) {
		if name == "core:state" {
			states <- data.(State)
		}
	})
	clash := NewClash(port, "")
	m.mu.Lock()
	m.state.Running = true
	m.state.ActiveNode = "node-a"
	m.state.NetworkStatus = "checking"
	m.clash = clash
	m.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		m.connectionHealthLoop(ctx, clash)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	waitForStatus := func(want string) {
		t.Helper()
		timer := time.NewTimer(2 * time.Second)
		defer timer.Stop()
		for {
			select {
			case state := <-states:
				if state.NetworkStatus == want {
					return
				}
			case <-timer.C:
				t.Fatalf("timed out waiting for network status %q; current=%q", want, m.State().NetworkStatus)
			}
		}
	}

	waitForStatus("online")
	reachable.Store(false)
	m.healthChecks <- struct{}{}
	waitForStatus("checking")
	m.healthChecks <- struct{}{}
	waitForStatus("offline")
	reachable.Store(true)
	m.healthChecks <- struct{}{}
	waitForStatus("online")
}

func freePort(t *testing.T, from int) int {
	t.Helper()
	for p := from; p < from+200; p++ {
		if PortFree(p) {
			return p
		}
	}
	t.Fatalf("no free port near %d", from)
	return 0
}

func TestManagerLifecycle(t *testing.T) {
	core := filepath.Join("..", "assets", "bin", "sing-box.exe")
	if _, err := os.Stat(core); err != nil {
		t.Skip("core binary not found")
	}

	dir := t.TempDir()
	store := NewStore(dir)

	mixed := freePort(t, 32000)
	clashPort := freePort(t, mixed+1)

	set := defaultSettings()
	set.MixedPort = mixed
	set.ClashPort = clashPort
	set.SystemProxy = false
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}

	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	profile := Profile{ID: "test", Name: "test", UpdatedAt: Touch(), Nodes: nodes}
	if err := store.SaveProfiles([]Profile{profile}); err != nil {
		t.Fatal(err)
	}

	var events []string
	m := NewManager(store, core, func(name string, _ any) { events = append(events, name) })
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}

	if err := m.Start(); err != nil {
		for _, l := range m.Logs() {
			t.Logf("[%s] %s", l.Level, l.Message)
		}
		t.Fatalf("start: %v", err)
	}
	if !m.State().Running {
		t.Fatal("state is not running after start")
	}

	// the core must be reachable through the Clash API
	if err := m.SelectNode(nodes[1].Tag); err != nil {
		t.Fatalf("select node: %v", err)
	}
	if got := m.State().ActiveNode; got != nodes[1].Tag {
		t.Fatalf("active node = %q, want %q", got, nodes[1].Tag)
	}

	// mixed inbound must accept connections
	time.Sleep(300 * time.Millisecond)
	conn, err := dialTCP("127.0.0.1", mixed)
	if err != nil {
		t.Fatalf("mixed inbound is not listening: %v", err)
	}
	_ = conn.Close()

	if err := m.Stop(); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if m.State().Running {
		t.Fatal("state still running after stop")
	}

	found := false
	for _, e := range events {
		if e == "core:state" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("no state events emitted: %v", events)
	}
}

func TestUpdateSettingsSurfacesProxyError(t *testing.T) {
	oldApply := applySystemProxy
	defer func() { applySystemProxy = oldApply }()
	applySystemProxy = func(host string, port int, enable bool) error {
		return errors.New("registry недоступен")
	}

	dir := t.TempDir()
	store := NewStore(dir)
	set := defaultSettings()
	set.SystemProxy = true
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}

	m := NewManager(store, "", nil)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.state.Running = true
	m.state.SystemProxy = true
	m.mu.Unlock()

	patch := set
	patch.SystemProxy = false
	if err := m.UpdateSettings(patch); err == nil {
		t.Fatal("expected system proxy error")
	}
	if got := m.State().SystemProxy; !got {
		t.Fatal("state changed even though proxy was not disabled")
	}
	saved, err := store.LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.SystemProxy {
		t.Fatal("failed setting was persisted")
	}
}

func TestRemoveActiveProfileUpdatesStateAndSignalsStaleConfig(t *testing.T) {
	store := NewStore(t.TempDir())
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveProfiles([]Profile{{ID: "active", Name: "active", Nodes: nodes}, {ID: "next", Name: "next", Nodes: nodes}}); err != nil {
		t.Fatal(err)
	}
	set := defaultSettings()
	set.ActiveProfile = "active"
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	var staleEvents int
	m := NewManager(store, "", func(name string, _ any) {
		if name == "core:config-stale" {
			staleEvents++
		}
	})
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.state.Running = true
	m.mu.Unlock()
	if err := m.RemoveProfile("active"); err != nil {
		t.Fatal(err)
	}
	if got := m.State().ActiveProfile; got != "next" {
		t.Fatalf("state active profile = %q, want next", got)
	}
	if got := staleEvents; got != 1 {
		t.Fatalf("stale events = %d, want 1", got)
	}
	saved, err := store.LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.ActiveProfile != "next" {
		t.Fatalf("persisted active profile = %q, want next", saved.ActiveProfile)
	}
}

func TestSaveProfileRollsBackWhenProfileWriteFails(t *testing.T) {
	store := NewStore(t.TempDir())
	m := NewManager(store, "", nil)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	store.writeHook = func(name string, _ []byte) error {
		if name == "profiles.json" {
			return errors.New("disk full")
		}
		return nil
	}
	if err := m.SaveProfile(Profile{ID: "p", Name: "new"}); err == nil {
		t.Fatal("expected persistence error")
	}
	if got := len(m.Profiles()); got != 0 {
		t.Fatalf("in-memory profiles after rollback = %d, want 0", got)
	}
	if got := m.Settings().ActiveProfile; got != "" {
		t.Fatalf("active profile after rollback = %q", got)
	}
}

func TestSaveProfileRollsBackWhenSettingsWriteFails(t *testing.T) {
	store := NewStore(t.TempDir())
	m := NewManager(store, "", nil)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	store.writeHook = func(name string, _ []byte) error {
		if name == "settings.json" {
			return errors.New("disk full")
		}
		return nil
	}
	if err := m.SaveProfile(Profile{ID: "p", Name: "new"}); err == nil {
		t.Fatal("expected persistence error")
	}
	if got := len(m.Profiles()); got != 0 {
		t.Fatalf("in-memory profiles after rollback = %d, want 0", got)
	}
	if got := m.Settings().ActiveProfile; got != "" {
		t.Fatalf("active profile after rollback = %q", got)
	}
	store.writeHook = nil
	profiles, err := store.LoadProfiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Fatalf("persisted profiles after rollback = %d, want 0", len(profiles))
	}
}

func TestPingAllDoesNotRewriteProfiles(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"delay":42}`))
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	store := NewStore(dir)
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveProfiles([]Profile{{ID: "p", Name: "p", Nodes: nodes}}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(store.Path("profiles.json"))
	if err != nil {
		t.Fatal(err)
	}

	m := NewManager(store, "", nil)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.state.Running = true
	m.clash = NewClash(port, "")
	m.mu.Unlock()

	if got := m.PingAll("http://example.com"); len(got) == 0 {
		t.Fatal("no nodes pinged")
	}
	after, err := os.ReadFile(store.Path("profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("profiles.json was rewritten by ping")
	}
}

func TestSelectNodeKeepsOldNodeOnAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	store := NewStore(dir)
	set := defaultSettings()
	set.ActiveNode = "old"
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}

	m := NewManager(store, "", nil)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.state.Running = true
	m.clash = NewClash(port, "")
	m.mu.Unlock()

	if err := m.SelectNode("new"); err == nil {
		t.Fatal("expected Clash API error")
	}
	if got := m.State().ActiveNode; got != "old" {
		t.Fatalf("active node = %q, want old", got)
	}
	saved, err := store.LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.ActiveNode != "old" {
		t.Fatalf("saved node = %q, want old", saved.ActiveNode)
	}
}

func TestSaveProfileMarksConfigStaleWhenRunning(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)

	var events []string
	m := NewManager(store, "", func(name string, _ any) { events = append(events, name) })
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	p := Profile{ID: "p", Name: "p", Nodes: nodes}
	if err := m.SaveProfile(p); err != nil {
		t.Fatal(err)
	}

	m.mu.Lock()
	m.state.Running = true
	m.mu.Unlock()
	p.Name = "updated"
	if err := m.SaveProfile(p); err != nil {
		t.Fatal(err)
	}

	found := false
	for _, name := range events {
		if name == "core:config-stale" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no config-stale event: %v", events)
	}
}

func TestSaveProfilesStripsDelayWithoutMutatingInput(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	nodes[0].Delay = 321
	profile := Profile{ID: "p", Name: "p", Nodes: nodes}

	if err := store.SaveProfiles([]Profile{profile}); err != nil {
		t.Fatal(err)
	}
	if profile.Nodes[0].Delay != 321 {
		t.Fatal("SaveProfiles mutated the caller's nodes")
	}

	raw, err := os.ReadFile(store.Path("profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"delay":321`) {
		t.Fatal("stale delay was persisted")
	}
}

func TestLoadResetsNodeDelay(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)

	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) == 0 {
		t.Fatal("no sample nodes")
	}
	nodes[0].Delay = 321
	if err := store.SaveProfiles([]Profile{{ID: "p", Name: "p", Nodes: nodes}}); err != nil {
		t.Fatal(err)
	}

	m := NewManager(store, "", nil)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	for _, n := range m.Profiles()[0].Nodes {
		if n.Delay != -1 {
			t.Fatalf("delay = %d, want -1 after restart", n.Delay)
		}
	}
}

func stubSystemProxy(t *testing.T) {
	t.Helper()
	old := applySystemProxy
	applySystemProxy = func(host string, port int, enable bool) error { return nil }
	t.Cleanup(func() { applySystemProxy = old })
}

func TestStartDisablesTunWithoutAdmin(t *testing.T) {
	core := filepath.Join("..", "assets", "bin", "sing-box.exe")
	if _, err := os.Stat(core); err != nil {
		t.Skip("core binary not found")
	}
	stubSystemProxy(t)
	oldAdmin := isAdmin
	isAdmin = func() bool { return false }
	t.Cleanup(func() { isAdmin = oldAdmin })

	dir := t.TempDir()
	store := NewStore(dir)
	mixed := freePort(t, 32100)
	clashPort := freePort(t, mixed+1)
	set := defaultSettings()
	set.MixedPort = mixed
	set.ClashPort = clashPort
	set.SystemProxy = false
	set.TunMode = true
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveProfiles([]Profile{{ID: "p", Name: "p", Nodes: nodes}}); err != nil {
		t.Fatal(err)
	}

	m := NewManager(store, core, nil)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(); err != nil {
		for _, l := range m.Logs() {
			t.Logf("[%s] %s", l.Level, l.Message)
		}
		t.Fatalf("start: %v", err)
	}
	defer m.Stop()

	saved, err := store.LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.TunMode {
		t.Fatal("tunMode was not disabled when running without admin")
	}
	conn, err := dialTCP("127.0.0.1", mixed)
	if err != nil {
		t.Fatalf("mixed inbound is not listening after TUN fallback: %v", err)
	}
	_ = conn.Close()
}

func TestUpdateSettingsRestartsCoreOnPortChange(t *testing.T) {
	core := filepath.Join("..", "assets", "bin", "sing-box.exe")
	if _, err := os.Stat(core); err != nil {
		t.Skip("core binary not found")
	}
	stubSystemProxy(t)

	dir := t.TempDir()
	store := NewStore(dir)
	mixed := freePort(t, 32200)
	clashPort := freePort(t, mixed+1)
	newMixed := freePort(t, mixed+100)
	newClash := freePort(t, newMixed+1)
	set := defaultSettings()
	set.MixedPort = mixed
	set.ClashPort = clashPort
	set.SystemProxy = false
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveProfiles([]Profile{{ID: "p", Name: "p", Nodes: nodes}}); err != nil {
		t.Fatal(err)
	}

	m := NewManager(store, core, nil)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer m.Stop()

	patch := set
	patch.MixedPort = newMixed
	patch.ClashPort = newClash
	if err := m.UpdateSettings(patch); err != nil {
		t.Fatalf("port change: %v", err)
	}
	if got := m.State().MixedPort; got != newMixed {
		t.Fatalf("state mixed port = %d, want %d", got, newMixed)
	}
	conn, err := dialTCP("127.0.0.1", newMixed)
	if err != nil {
		t.Fatalf("core is not listening on the new mixed port %d: %v", newMixed, err)
	}
	_ = conn.Close()
	saved, err := store.LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.MixedPort != newMixed || saved.ClashPort != newClash {
		t.Fatalf("saved ports = %d/%d, want %d/%d", saved.MixedPort, saved.ClashPort, newMixed, newClash)
	}
}

func TestStartAfterStop(t *testing.T) {
	core := filepath.Join("..", "assets", "bin", "sing-box.exe")
	if _, err := os.Stat(core); err != nil {
		t.Skip("core binary not found")
	}
	stubSystemProxy(t)

	dir := t.TempDir()
	store := NewStore(dir)
	mixed := freePort(t, 32300)
	clashPort := freePort(t, mixed+1)
	set := defaultSettings()
	set.MixedPort = mixed
	set.ClashPort = clashPort
	set.SystemProxy = false
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveProfiles([]Profile{{ID: "p", Name: "p", Nodes: nodes}}); err != nil {
		t.Fatal(err)
	}

	m := NewManager(store, core, nil)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := m.Start(); err != nil {
			for _, l := range m.Logs() {
				t.Logf("[%s] %s", l.Level, l.Message)
			}
			t.Fatalf("start %d: %v", i+1, err)
		}
		conn, err := dialTCP("127.0.0.1", mixed)
		if err != nil {
			t.Fatalf("mixed inbound is not listening after start %d: %v", i+1, err)
		}
		_ = conn.Close()
		if err := m.Stop(); err != nil {
			t.Fatalf("stop %d: %v", i+1, err)
		}
	}
}

func TestKillSwitchOnUnexpectedExit(t *testing.T) {
	core := filepath.Join("..", "assets", "bin", "sing-box.exe")
	if _, err := os.Stat(core); err != nil {
		t.Skip("core binary not found")
	}

	type proxyCall struct {
		host   string
		port   int
		enable bool
	}
	var mu sync.Mutex
	var calls []proxyCall
	oldApply := applySystemProxy
	applySystemProxy = func(host string, port int, enable bool) error {
		mu.Lock()
		calls = append(calls, proxyCall{host, port, enable})
		mu.Unlock()
		return nil
	}
	defer func() { applySystemProxy = oldApply }()

	dir := t.TempDir()
	store := NewStore(dir)
	mixed := freePort(t, 32400)
	clashPort := freePort(t, mixed+1)
	set := defaultSettings()
	set.MixedPort = mixed
	set.ClashPort = clashPort
	set.SystemProxy = false
	set.KillSwitch = true
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	nodes, err := ParseLinks(sampleLinks)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveProfiles([]Profile{{ID: "p", Name: "p", Nodes: nodes}}); err != nil {
		t.Fatal(err)
	}

	m := NewManager(store, core, nil)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}

	m.mu.RLock()
	cmd := m.cmd
	done := m.waitDone
	m.mu.RUnlock()
	if cmd == nil || done == nil {
		t.Fatal("no process to kill")
	}
	_ = cmd.Process.Kill()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("watch did not report process exit")
	}

	mu.Lock()
	defer mu.Unlock()
	blocked := false
	for _, c := range calls {
		if c.enable && c.port == 9 {
			blocked = true
		}
	}
	if !blocked {
		t.Fatalf("kill switch did not set a dead proxy: %+v", calls)
	}
	if !strings.Contains(m.State().LastError, "системного прокси") {
		t.Fatalf("last error = %q", m.State().LastError)
	}
}

func TestKillSwitchReportsProxyFailureAsInactive(t *testing.T) {
	oldApply := applySystemProxy
	defer func() { applySystemProxy = oldApply }()
	blockErr := errors.New("registry unavailable")
	applySystemProxy = func(host string, port int, enable bool) error {
		if enable && port == 9 {
			return blockErr
		}
		return nil
	}
	m := NewManager(NewStore(t.TempDir()), "", nil)
	if m.activateKillSwitch() {
		t.Fatal("kill switch reported active despite proxy error")
	}
	if m.State().SystemProxy {
		t.Fatal("system proxy state claims blocking is active")
	}
	if !strings.Contains(m.State().LastError, "registry unavailable") {
		t.Fatalf("last error = %q", m.State().LastError)
	}
	logs := m.Logs()
	if len(logs) == 0 || !strings.Contains(logs[len(logs)-1].Message, "не установлен") {
		t.Fatalf("missing failure log: %+v", logs)
	}
}
