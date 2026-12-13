package core

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nsvl/kary/internal/assets"
)

const maxLogs = 400

// These are variables so tests can simulate a failed registry write or an
// unelevated process without depending on the machine running the tests.
var applySystemProxy = SetSystemProxy
var isAdmin = IsAdmin

// Manager owns the sing-box sidecar process and the app state.
type Manager struct {
	mu       sync.RWMutex
	store    *Store
	corePath string
	settings Settings
	profiles []Profile
	state    State

	clash        *Clash
	cmd          *exec.Cmd
	waitDone     chan struct{}
	cancel       context.CancelFunc
	healthChecks chan struct{}
	stopping     bool
	logs         []LogEntry
	emit         func(name string, data any)
}

func NewManager(store *Store, corePath string, emit func(string, any)) *Manager {
	m := &Manager{
		store:        store,
		corePath:     corePath,
		settings:     defaultSettings(),
		emit:         emit,
		healthChecks: make(chan struct{}, 1),
	}
	m.state = State{CoreVersion: assets.CoreVersion, MixedPort: m.settings.MixedPort, NetworkStatus: "unknown"}
	return m
}

// Load restores persisted settings and profiles.
func (m *Manager) Load() error {
	// Clear any stale system proxy left behind by a crash or sudden power-off.
	_ = applySystemProxy("", 0, false)
	set, err := m.store.LoadSettings()
	if err != nil {
		return err
	}
	profiles, err := m.store.LoadProfiles()
	if err != nil {
		return err
	}

	m.mu.Lock()
	m.settings = set
	for i := range profiles {
		profiles[i].Nodes = Hydrate(profiles[i].Nodes)
	}
	m.profiles = profiles
	m.state.MixedPort = set.MixedPort
	m.state.ActiveNode = set.ActiveNode
	m.state.ActiveProfile = set.ActiveProfile
	// Settings describe what to apply on connect; state describes what is
	// applied right now. The proxy is not applied until the core starts.
	m.state.SystemProxy = false
	m.state.NetworkStatus = "unknown"
	if p := m.activeProfileLocked(); p != nil {
		m.state.ActiveProfile = p.ID
	}
	m.mu.Unlock()
	return nil
}

func (m *Manager) State() State {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.state
}

func (m *Manager) Settings() Settings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings
}

func (m *Manager) Profiles() []Profile {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Profile, len(m.profiles))
	copy(out, m.profiles)
	return out
}

func (m *Manager) Logs() []LogEntry {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]LogEntry, len(m.logs))
	copy(out, m.logs)
	return out
}

// ActiveProfile returns the profile currently selected in settings.
func (m *Manager) ActiveProfile() *Profile {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p := m.activeProfileLocked()
	if p == nil {
		return nil
	}
	cp := *p
	cp.Nodes = append([]Node(nil), p.Nodes...)
	return &cp
}

func (m *Manager) activeProfileLocked() *Profile {
	for i := range m.profiles {
		if m.profiles[i].ID == m.settings.ActiveProfile {
			return &m.profiles[i]
		}
	}
	if len(m.profiles) > 0 {
		return &m.profiles[0]
	}
	return nil
}

// SaveProfile inserts or updates a subscription.
func (m *Manager) SaveProfile(p Profile) error {
	m.mu.Lock()
	oldProfiles := append([]Profile(nil), m.profiles...)
	oldSettings, oldStateProfile := m.settings, m.state.ActiveProfile
	replaced := false
	for i := range m.profiles {
		if m.profiles[i].ID == p.ID {
			m.profiles[i] = p
			replaced = true
			break
		}
	}
	if !replaced {
		m.profiles = append(m.profiles, p)
	}
	if m.settings.ActiveProfile == "" || m.settings.ActiveProfile != p.ID && !replaced {
		m.settings.ActiveProfile = p.ID
	}
	list := append([]Profile(nil), m.profiles...)
	set := m.settings
	m.state.ActiveProfile = set.ActiveProfile
	stale := replaced && set.ActiveProfile == p.ID && m.state.Running
	m.mu.Unlock()

	if err := m.store.SaveProfiles(list); err != nil {
		m.rollbackProfiles(oldProfiles, oldSettings, oldStateProfile)
		return err
	}
	if err := m.store.SaveSettings(set); err != nil {
		_ = m.store.SaveProfiles(oldProfiles)
		m.rollbackProfiles(oldProfiles, oldSettings, oldStateProfile)
		return err
	}
	m.emitState()
	if stale {
		m.notifyConfigStale()
	}
	return nil
}

func (m *Manager) RenameProfile(id, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("имя профиля не может быть пустым")
	}
	for _, p := range m.Profiles() {
		if p.ID == id {
			p.Name = name
			return m.SaveProfile(p)
		}
	}
	return errors.New("подписка не найдена")
}

// RemoveProfile deletes a subscription and switches to another one if needed.
func (m *Manager) RemoveProfile(id string) error {
	m.mu.Lock()
	oldProfiles := append([]Profile(nil), m.profiles...)
	oldSettings, oldStateProfile := m.settings, m.state.ActiveProfile
	runningActiveRemoved := m.state.Running && m.settings.ActiveProfile == id
	out := m.profiles[:0]
	for _, p := range m.profiles {
		if p.ID != id {
			out = append(out, p)
		}
	}
	m.profiles = out
	if m.settings.ActiveProfile == id {
		m.settings.ActiveProfile = ""
		if len(m.profiles) > 0 {
			m.settings.ActiveProfile = m.profiles[0].ID
		}
	}
	list := append([]Profile(nil), m.profiles...)
	set := m.settings
	m.mu.Unlock()

	if err := m.store.SaveProfiles(list); err != nil {
		m.rollbackProfiles(oldProfiles, oldSettings, oldStateProfile)
		return err
	}
	if err := m.store.SaveSettings(set); err != nil {
		_ = m.store.SaveProfiles(oldProfiles)
		m.rollbackProfiles(oldProfiles, oldSettings, oldStateProfile)
		return err
	}
	m.mu.Lock()
	m.state.ActiveProfile = set.ActiveProfile
	m.mu.Unlock()
	m.emitState()
	if runningActiveRemoved {
		m.notifyConfigStale()
	}
	return nil
}

func (m *Manager) rollbackProfiles(profiles []Profile, settings Settings, stateProfile string) {
	m.mu.Lock()
	m.profiles, m.settings, m.state.ActiveProfile = profiles, settings, stateProfile
	m.mu.Unlock()
}

// UseProfile switches the active subscription.
func (m *Manager) UseProfile(id string) error {
	m.mu.Lock()
	old := m.settings.ActiveProfile
	stale := m.state.Running && old != "" && old != id
	m.settings.ActiveProfile = id
	m.state.ActiveProfile = id
	set := m.settings
	m.mu.Unlock()

	if err := m.store.SaveSettings(set); err != nil {
		return err
	}
	m.emitState()
	if stale {
		m.notifyConfigStale()
	}
	return nil
}

// notifyConfigStale tells the UI that the running core still uses the old config.
func (m *Manager) notifyConfigStale() {
	m.AddLog("warn", "подписка обновлена — переподключитесь, чтобы применить новые узлы")
	m.Emit("core:config-stale", nil)
}

// UpdateSettings patches ports and toggles.
func (m *Manager) UpdateSettings(patch Settings) error {
	m.mu.Lock()
	previous := m.settings
	oldAutostart := m.settings.LaunchAtLogin
	oldProxy := m.settings.SystemProxy
	oldMixedPort := m.settings.MixedPort
	oldClashPort := m.settings.ClashPort
	oldDnsMode := m.settings.DnsMode
	oldDnsServer := m.settings.DnsServer
	oldFakeIP := m.settings.FakeIP
	oldSplitDNS := m.settings.SplitDNS
	if patch.MixedPort > 0 && patch.MixedPort != m.settings.MixedPort {
		m.settings.MixedPort = patch.MixedPort
		m.state.MixedPort = patch.MixedPort
	}
	if patch.ClashPort > 0 {
		m.settings.ClashPort = patch.ClashPort
	}
	m.settings.SystemProxy = patch.SystemProxy
	m.settings.LaunchAtLogin = patch.LaunchAtLogin
	m.settings.BetaChannel = patch.BetaChannel
	m.settings.TunMode = patch.TunMode
	m.settings.KillSwitch = patch.KillSwitch
	m.settings.DnsMode = patch.DnsMode
	m.settings.DnsServer = patch.DnsServer
	m.settings.FakeIP = patch.FakeIP
	m.settings.SplitDNS = patch.SplitDNS
	m.settings.CustomRules = patch.CustomRules
	if patch.PingMethod != "" {
		m.settings.PingMethod = patch.PingMethod
	}
	if patch.PingDisplay != "" {
		m.settings.PingDisplay = patch.PingDisplay
	}
	set := m.settings
	running := m.state.Running
	portsChanged := running && (oldMixedPort != set.MixedPort || oldClashPort != set.ClashPort)
	configChanged := running && (oldDnsMode != set.DnsMode || oldDnsServer != set.DnsServer || oldFakeIP != set.FakeIP || oldSplitDNS != set.SplitDNS)
	m.mu.Unlock()

	// Apply first: never persist a setting we could not actually apply.
	appliedProxy := false
	if oldProxy && !set.SystemProxy {
		if err := applySystemProxy("", 0, false); err != nil {
			return fmt.Errorf("системный прокси: %w", err)
		}
	} else if set.SystemProxy && running && (!oldProxy || oldMixedPort != set.MixedPort) {
		if err := applySystemProxy("127.0.0.1", set.MixedPort, true); err != nil {
			return fmt.Errorf("системный прокси: %w", err)
		}
		appliedProxy = true
	}

	if err := m.store.SaveSettings(set); err != nil {
		m.mu.Lock()
		m.settings = previous
		m.state.MixedPort = previous.MixedPort
		m.mu.Unlock()
		return err
	}
	if set.LaunchAtLogin != oldAutostart {
		if err := SetLaunchAtLogin(set.LaunchAtLogin); err != nil {
			_ = m.store.SaveSettings(previous)
			m.mu.Lock()
			m.settings = previous
			m.state.MixedPort = previous.MixedPort
			m.mu.Unlock()
			return fmt.Errorf("автозапуск: %w", err)
		}
	}

	m.mu.Lock()
	if !set.SystemProxy {
		m.state.SystemProxy = false
	} else if appliedProxy {
		m.state.SystemProxy = true
	}
	m.mu.Unlock()
	m.emitState()

	// Restart the core for listener or DNS changes and report failure to the UI.
	if portsChanged || configChanged {
		m.AddLog("warn", "настройки изменились — перезапускаю ядро")
		if err := m.Stop(); err != nil {
			return fmt.Errorf("перезапуск ядра (остановка): %w", err)
		}
		if err := m.Start(); err != nil {
			m.AddLog("error", "ядро не запустилось после изменения DNS/портов: "+err.Error())
			return fmt.Errorf("перезапуск ядра (запуск): %w", err)
		}
	}
	return nil
}

// ApplyLaunchAtLogin reconciles the registry entry with the saved setting on startup.
func (m *Manager) ApplyLaunchAtLogin() error {
	m.mu.RLock()
	enabled := m.settings.LaunchAtLogin
	m.mu.RUnlock()
	if err := SetLaunchAtLogin(enabled); err != nil {
		return fmt.Errorf("автозапуск: %w", err)
	}
	return nil
}

// Start launches the core with the active subscription.
func (m *Manager) Start() error {
	m.mu.Lock()
	if m.state.Running || m.state.Starting {
		m.mu.Unlock()
		return nil
	}
	p := m.activeProfileLocked()
	if p == nil || len(p.Nodes) == 0 {
		m.mu.Unlock()
		return errors.New("сначала добавь подписку")
	}
	if !PortFree(m.settings.MixedPort) {
		port := m.settings.MixedPort
		m.mu.Unlock()
		return fmt.Errorf("порт %d занят другим приложением", port)
	}
	if !PortFree(m.settings.ClashPort) {
		port := m.settings.ClashPort
		m.mu.Unlock()
		return fmt.Errorf("порт управления %d занят", port)
	}

	// A saved TUN flag does not survive a restart without elevation. Fall back to
	// the mixed proxy instead of letting sing-box die with "Access is denied".
	tunMode := m.settings.TunMode
	if tunMode && !isAdmin() {
		tunMode = false
		m.settings.TunMode = false
		set := m.settings
		m.mu.Unlock()
		if err := m.store.SaveSettings(set); err != nil {
			m.AddLog("warn", fmt.Sprintf("TUN без прав администратора недоступен: %v", err))
		} else {
			m.AddLog("warn", "TUN-режим требует прав администратора — включён обычный прокси")
		}
		m.mu.Lock()
		p = m.activeProfileLocked()
		if p == nil || len(p.Nodes) == 0 {
			m.mu.Unlock()
			return errors.New("сначала добавь подписку")
		}
	}

	allRules := append([]RouteRule(nil), m.settings.CustomRules...)
	allRules = append(allRules, p.Rules...)
	cfg, err := BuildConfigWithSettings(p.Nodes, allRules, m.settings, tunMode)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	m.state.Starting = true
	m.state.NetworkStatus = "checking"
	m.state.LastError = ""
	m.stopping = false
	mixedPort := m.settings.MixedPort
	clashPort := m.settings.ClashPort
	secret := m.settings.ClashSecret
	sysProxy := m.settings.SystemProxy
	activeNode := m.settings.ActiveNode
	m.mu.Unlock()
	m.emitState()

	cfgPath, err := m.cacheRuleSetsAndWrite(cfg)
	if err != nil {
		m.fail(err)
		return err
	}

	startTime := time.Now().UnixMilli()
	cmd := exec.Command(m.corePath, "run", "-c", cfgPath, "--disable-color")
	hideWindow(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		m.fail(err)
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		m.fail(err)
		return err
	}
	if err := cmd.Start(); err != nil {
		m.fail(err)
		return err
	}

	done := make(chan struct{})
	monitorCtx, monitorCancel := context.WithCancel(context.Background())
	clashClient := NewClash(clashPort, secret)
	m.mu.Lock()
	m.cmd = cmd
	m.waitDone = done
	m.cancel = monitorCancel
	m.stopping = false
	m.clash = clashClient
	m.mu.Unlock()

	go m.pump(stdout)
	go m.pump(stderr)
	go m.watch(cmd, done)

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	readyCh := make(chan error, 1)
	go func() { readyCh <- m.clash.WaitReady(ctx, 8*time.Second) }()
	var readyErr error
	select {
	case readyErr = <-readyCh:
	case <-done:
		readyErr = errors.New("ядро завершилось при запуске")
	}
	cancel()
	if readyErr != nil {
		_ = m.Stop()
		if cause := m.startupError(startTime); cause != "" {
			readyErr = errors.New(cause)
		}
		m.fail(fmt.Errorf("ядро не запустилось: %w", readyErr))
		return readyErr
	}

	if activeNode != "" {
		selectCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = m.clash.Select(selectCtx, "proxy", activeNode)
		cancel()
	}

	m.mu.Lock()
	m.state.Running = true
	m.state.Starting = false
	m.state.StartedAt = time.Now().Unix()
	m.state.MixedPort = mixedPort
	m.mu.Unlock()
	m.emitState()
	m.addLog(LogEntry{Level: "info", Message: fmt.Sprintf("ядро запущено, mixed порт %d", mixedPort), Time: time.Now().UnixMilli()})

	if sysProxy {
		if err := applySystemProxy("127.0.0.1", mixedPort, true); err == nil {
			m.mu.Lock()
			m.state.SystemProxy = true
			m.mu.Unlock()
			m.emitState()
		} else {
			m.addLog(LogEntry{Level: "error", Message: "системный прокси: " + err.Error(), Time: time.Now().UnixMilli()})
		}
	}

	go m.trafficLoop(monitorCtx, clashClient)
	go m.connectionHealthLoop(monitorCtx, clashClient)
	return nil
}

// Stop terminates the core and restores the system proxy.
func (m *Manager) Stop() error {
	m.mu.Lock()
	if m.cmd == nil {
		m.state.Running = false
		m.state.Starting = false
		m.state.NetworkStatus = "unknown"
		m.mu.Unlock()
		m.emitState()
		return nil
	}
	cmd := m.cmd
	done := m.waitDone
	m.stopping = true
	m.mu.Unlock()

	// Restore the proxy before shutting the core down so applications are not
	// briefly pointed at a port that is already gone.
	_ = applySystemProxy("", 0, false)

	if err := signalCoreGraceful(cmd.Process); err != nil {
		m.addLog(LogEntry{Level: "warn", Message: "мягкая остановка ядра недоступна: " + err.Error(), Time: time.Now().UnixMilli()})
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		m.addLog(LogEntry{Level: "warn", Message: "ядро не вышло за 5 с — завершается принудительно", Time: time.Now().UnixMilli()})
		_ = cmd.Process.Kill()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}

	m.mu.Lock()
	m.cmd = nil
	m.waitDone = nil
	m.clash = nil
	m.state.Running = false
	m.state.Starting = false
	m.state.SystemProxy = false
	m.state.NetworkStatus = "unknown"
	m.state.StartedAt = 0
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.mu.Unlock()

	m.emitState()
	m.addLog(LogEntry{Level: "info", Message: "ядро остановлено", Time: time.Now().UnixMilli()})
	return nil
}

// SelectNode switches the active outbound and remembers it.
func (m *Manager) SelectNode(tag string) error {
	m.mu.RLock()
	clash := m.clash
	running := m.state.Running
	oldTag := m.settings.ActiveNode
	m.mu.RUnlock()

	if running && clash != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := clash.Select(ctx, "proxy", tag)
		cancel()
		if err != nil {
			m.AddLog("error", fmt.Sprintf("не удалось выбрать узел %s: %v", tag, err))
			return err
		}
	}

	m.mu.Lock()
	m.settings.ActiveNode = tag
	m.state.ActiveNode = tag
	if running {
		m.state.NetworkStatus = "checking"
	}
	set := m.settings
	m.mu.Unlock()

	if err := m.store.SaveSettings(set); err != nil {
		m.mu.Lock()
		m.settings.ActiveNode = oldTag
		m.state.ActiveNode = oldTag
		m.mu.Unlock()
		m.AddLog("error", fmt.Sprintf("не удалось сохранить узел: %v", err))
		return fmt.Errorf("сохранить узел: %w", err)
	}
	m.emitState()
	if running {
		select {
		case m.healthChecks <- struct{}{}:
		default:
		}
	}
	return nil
}

// PingAll measures latency for every node of the active profile.
func (m *Manager) PingAll(testURL string) []Node {
	m.mu.Lock()
	p := m.activeProfileLocked()
	clash := m.clash
	running := m.state.Running
	method := m.settings.PingMethod
	var nodes []Node
	if p != nil {
		nodes = append([]Node(nil), p.Nodes...)
	}
	m.mu.Unlock()

	if len(nodes) == 0 {
		return nodes
	}
	if method == "" {
		method = "proxy_get"
	}
	useTCP := method == "tcp" || ((method == "proxy_get" || method == "proxy_head") && (!running || clash == nil))
	useICMP := method == "icmp"
	if testURL == "" {
		testURL = "https://www.gstatic.com/generate_204"
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i := range nodes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			host, port := nodeEndpoint(nodes[i])
			switch {
			case useICMP:
				nodes[i].Delay = icmpPing(host)
			case useTCP:
				nodes[i].Delay = tcpPing(host, port)
			default:
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				d, err := clash.Delay(ctx, nodes[i].Tag, testURL, 4000)
				if err != nil {
					nodes[i].Delay = -1
				} else {
					nodes[i].Delay = d
				}
			}
		}(i)
	}
	wg.Wait()

	m.mu.Lock()
	if p := m.activeProfileLocked(); p != nil {
		for i := range p.Nodes {
			for _, n := range nodes {
				if p.Nodes[i].Tag == n.Tag {
					p.Nodes[i].Delay = n.Delay
				}
			}
		}
	}
	m.mu.Unlock()
	// Delays are in-memory only; writing profiles here would just churn the file.
	m.emitState()
	return nodes
}

func nodeEndpoint(n Node) (string, int) {
	host, port := n.Host, n.Port
	if host == "" && n.Outbound != nil {
		if s, ok := n.Outbound["server"].(string); ok {
			host = s
		}
	}
	if port <= 0 && n.Outbound != nil {
		switch v := n.Outbound["server_port"].(type) {
		case int:
			port = v
		case float64:
			port = int(v)
		}
	}
	return host, port
}

func tcpPing(host string, port int) int {
	if host == "" || port <= 0 {
		return -1
	}
	start := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 3*time.Second)
	if err != nil {
		return -1
	}
	_ = conn.Close()
	ms := int(time.Since(start).Milliseconds())
	if ms < 1 {
		ms = 1
	}
	return ms
}

func icmpPing(host string) int {
	if host == "" {
		return -1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	start := time.Now()
	cmd := exec.CommandContext(ctx, "ping", "-n", "1", "-w", "2000", host)
	hideWindow(cmd)
	if err := cmd.Run(); err != nil {
		return -1
	}
	ms := int(time.Since(start).Milliseconds())
	if ms < 1 {
		ms = 1
	}
	return ms
}

func (m *Manager) watch(cmd *exec.Cmd, done chan struct{}) {
	err := cmd.Wait()
	m.mu.Lock()
	stopping := m.stopping
	wasActive := m.state.Running || m.state.Starting
	killWanted := m.settings.KillSwitch && !stopping && wasActive
	// The kill switch points the system proxy at a dead port. In TUN mode the
	// system proxy is not used at all, so that trick would protect nothing.
	kill := killWanted && !m.settings.TunMode
	m.cmd = nil
	m.waitDone = nil
	m.clash = nil
	m.state.Running = false
	m.state.Starting = false
	m.state.StartedAt = 0
	m.state.NetworkStatus = "unknown"
	if !stopping && wasActive {
		m.state.LastError = "ядро завершилось неожиданно"
	}
	if kill {
		m.state.SystemProxy = false // updated only after the proxy change succeeds
		m.state.LastError = "защита системного прокси: ядро упало; переключение выполняется"
	} else {
		m.state.SystemProxy = false
	}
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.mu.Unlock()

	if !stopping && wasActive {
		body := "Прокси перестал работать. Переподключитесь."
		if kill {
			body = "Ядро отключилось. Проверяется блокировка через системный прокси."
		}
		m.Emit("core:notice", map[string]any{"title": "Ядро отключилось", "body": body})
	}

	if !stopping {
		if killWanted && !kill {
			m.addLog(LogEntry{Level: "warn", Message: "защита системного прокси не применяется в TUN-режиме", Time: time.Now().UnixMilli()})
		}
		if kill {
			// Point the system proxy at a dead port so applications using it fail closed
			// instead of silently bypassing the core when it disappears.
			m.activateKillSwitch()
			if m.emit != nil {
				m.emit("core:kill-switch", map[string]any{"active": true})
			}
		} else {
			_ = applySystemProxy("", 0, false)
		}
		if err != nil {
			m.addLog(LogEntry{Level: "error", Message: "ядро вышло: " + err.Error(), Time: time.Now().UnixMilli()})
		}
	} else {
		_ = applySystemProxy("", 0, false)
	}
	m.emitState()
	close(done)
}

func (m *Manager) activateKillSwitch() bool {
	err := applySystemProxy("127.0.0.1", 9, true)
	m.mu.Lock()
	if err != nil {
		m.state.SystemProxy = false
		m.state.LastError = "защита системного прокси не установлена: " + err.Error()
	} else {
		m.state.SystemProxy = true
		m.state.LastError = "защита системного прокси активна; приложения с прямым доступом не блокируются"
	}
	m.mu.Unlock()
	if err != nil {
		m.addLog(LogEntry{Level: "error", Message: "защита системного прокси не установлена: " + err.Error(), Time: time.Now().UnixMilli()})
		return false
	}
	m.addLog(LogEntry{Level: "error", Message: "защита системного прокси активна; приложения с прямым доступом не блокируются", Time: time.Now().UnixMilli()})
	return true
}

func (m *Manager) trafficLoop(ctx context.Context, clash *Clash) {
	ch, err := clash.Traffic(ctx)
	if err != nil {
		return
	}
	for t := range ch {
		if m.emit != nil {
			m.emit("core:traffic", t)
		}
	}
}

const connectionCheckURL = "https://www.gstatic.com/generate_204"

func (m *Manager) connectionHealthLoop(ctx context.Context, clash *Clash) {
	// Every probe is a TLS round trip through the tunnel, so it costs the
	// subscription a few kilobytes. 30s halves that without making a manual
	// server switch feel slow: SelectNode nudges m.healthChecks directly.
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	failures := 0
	lastTag := ""
	check := func() {
		m.mu.RLock()
		running := m.state.Running && m.clash == clash
		tag := m.state.ActiveNode
		if tag == "" {
			if profile := m.activeProfileLocked(); profile != nil && len(profile.Nodes) > 0 {
				tag = profile.Nodes[0].Tag
			}
		}
		m.mu.RUnlock()
		if !running || tag == "" {
			return
		}
		if tag != lastTag {
			failures = 0
			lastTag = tag
		}

		checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		_, err := clash.Delay(checkCtx, tag, connectionCheckURL, 4000)
		cancel()
		status := "online"
		if err != nil {
			failures++
			status = "checking"
			if failures >= 2 {
				status = "offline"
			}
		} else {
			failures = 0
		}

		m.mu.Lock()
		if m.clash != clash || !m.state.Running || (m.state.ActiveNode != "" && m.state.ActiveNode != tag) {
			m.mu.Unlock()
			return
		}
		previous := m.state.NetworkStatus
		m.state.NetworkStatus = status
		m.mu.Unlock()
		if status != previous {
			m.emitState()
			if status == "offline" {
				m.AddLog("warn", "нет связи с выбранным VPN-сервером; проверка будет повторена автоматически")
			} else if status == "online" && previous == "offline" {
				m.AddLog("info", "связь с VPN-сервером восстановлена")
			}
		}
	}

	check()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			check()
		case <-m.healthChecks:
			check()
		}
	}
}

func (m *Manager) pump(r interface{ Read([]byte) (int, error) }) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 256*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		level := "info"
		low := strings.ToLower(line)
		switch {
		case strings.Contains(low, "error"), strings.Contains(low, "fatal"), strings.Contains(low, "panic"):
			level = "error"
		case strings.Contains(low, "warn"):
			level = "warn"
		case strings.Contains(low, "debug"):
			level = "debug"
		}
		m.addLog(LogEntry{Level: level, Message: line, Time: time.Now().UnixMilli()})
	}
}

func (m *Manager) addLog(e LogEntry) {
	m.mu.Lock()
	m.logs = append(m.logs, e)
	if len(m.logs) > maxLogs {
		m.logs = m.logs[len(m.logs)-maxLogs:]
	}
	m.mu.Unlock()
	if m.emit != nil {
		m.emit("core:log", e)
	}
}

// cacheRuleSetsAndWrite replaces remote rule-set URLs with local cached copies
// when possible, then writes the final config to disk.
func (m *Manager) cacheRuleSetsAndWrite(cfg []byte) (string, error) {
	var root map[string]any
	if err := json.Unmarshal(cfg, &root); err != nil {
		return "", err
	}
	if route, ok := root["route"].(map[string]any); ok {
		if sets, ok := route["rule_set"].([]any); ok {
			client := newRuleSetClient()
			for _, item := range sets {
				set, ok := item.(map[string]any)
				if !ok || set["type"] != "remote" {
					continue
				}
				rawURL, _ := set["url"].(string)
				if rawURL == "" {
					continue
				}
				path, err := ensureRuleSet(client, m.store.Dir(), rawURL)
				if err != nil {
					m.AddLog("warn", fmt.Sprintf("rule-set %s: %v — используется удалённый источник", rawURL, err))
					continue
				}
				set["type"] = "local"
				set["path"] = path
				delete(set, "url")
				delete(set, "download_detour")
			}
		}
	}
	final, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return "", err
	}
	return m.store.WriteConfig(final)
}

// startupError returns the most recent error line emitted by the core while it
// was starting. WaitReady only sees a timeout, but the process log usually says
// exactly why the core exited.
func (m *Manager) startupError(since int64) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := len(m.logs) - 1; i >= 0; i-- {
		if m.logs[i].Time >= since && m.logs[i].Level == "error" {
			return m.logs[i].Message
		}
	}
	return ""
}

func (m *Manager) fail(err error) {
	m.mu.Lock()
	m.state.Starting = false
	m.state.Running = false
	m.state.NetworkStatus = "unknown"
	m.state.LastError = err.Error()
	m.mu.Unlock()
	m.emitState()
	m.addLog(LogEntry{Level: "error", Message: err.Error(), Time: time.Now().UnixMilli()})
}

func (m *Manager) emitState() {
	if m.emit == nil {
		return
	}
	m.mu.RLock()
	st := m.state
	m.mu.RUnlock()
	m.emit("core:state", st)
}

// AddLog appends a line to the shared log and notifies the UI.
func (m *Manager) AddLog(level, message string) {
	m.addLog(LogEntry{Level: level, Message: message, Time: time.Now().UnixMilli()})
}

// Emit forwards a named event to the UI.
func (m *Manager) Emit(name string, data any) {
	if m.emit != nil {
		m.emit(name, data)
	}
}

// Shutdown is called on app exit.
func (m *Manager) Shutdown() {
	_ = m.Stop()
	_ = os.Remove(m.store.Path("config.json"))
}

func (m *Manager) DataDir() string { return m.store.Dir() }

func (m *Manager) CorePath() string { return m.corePath }

// CorePID returns the PID of the sing-box process started by KARY, if any.
// It is used to avoid reporting our own core as a conflicting VPN process.
func (m *Manager) CorePID() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.cmd == nil || m.cmd.Process == nil {
		return 0
	}
	return m.cmd.Process.Pid
}
