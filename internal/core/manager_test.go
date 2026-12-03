package core

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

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
