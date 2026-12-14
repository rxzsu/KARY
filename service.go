package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nsvl/kary/internal/core"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// CoreService is the bridge exposed to the frontend.
type CoreService struct {
	mgr     *core.Manager
	app     *application.App
	mainWin *application.WebviewWindow
	trayWin *application.WebviewWindow

	autoMu     sync.Mutex
	autoCancel context.CancelFunc

	updateMu     sync.RWMutex
	latestUpdate UpdateInfo

	noticeMu sync.Mutex
	notices  map[string]time.Time

	providerLogoCache sync.Map
}

var updateHTTPClient = func(s *CoreService) *http.Client { return s.proxyHTTPClient(60 * time.Second) }

func (s *CoreService) ShowMainWindow() {
	if s.trayWin != nil {
		s.trayWin.Hide()
	}
	if s.mainWin != nil {
		s.mainWin.Show()
		s.mainWin.Focus()
	}
}

func (s *CoreService) QuitApp() {
	if s.app != nil {
		s.app.Quit()
	}
}

func (s *CoreService) IsAdmin() bool {
	return core.IsAdmin()
}

func (s *CoreService) RestartAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	ps := fmt.Sprintf(`Start-Process -FilePath '%s' -Verb RunAs`, strings.ReplaceAll(exe, "'", "''"))
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps)
	core.HideWindow(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	s.QuitApp()
	return nil
}

func NewCoreService(mgr *core.Manager) *CoreService {
	return &CoreService{mgr: mgr, notices: make(map[string]time.Time)}
}

// startAutoUpdate refreshes subscriptions once a minute when their
// profile-update-interval has elapsed. Safe to call more than once.
func (s *CoreService) startAutoUpdate() {
	s.autoMu.Lock()
	if s.autoCancel != nil {
		s.autoMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.autoCancel = cancel
	s.autoMu.Unlock()

	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		s.autoUpdatePass(time.Now())
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.autoUpdatePass(time.Now())
			}
		}
	}()
}

// stopAutoUpdate stops the background checker.
func (s *CoreService) stopAutoUpdate() {
	s.autoMu.Lock()
	defer s.autoMu.Unlock()
	if s.autoCancel != nil {
		s.autoCancel()
		s.autoCancel = nil
	}
}

func (s *CoreService) autoUpdatePass(now time.Time) {
	s.checkProfileNotices(now)
	updated := false
	for _, p := range s.mgr.Profiles() {
		if p.SubURL == "" || p.UpdateInterval <= 0 {
			continue
		}
		if p.UpdatedAt > 0 && now.Unix()-p.UpdatedAt < int64(p.UpdateInterval)*3600 {
			continue
		}
		if _, err := s.refreshProfile(p.ID, p.AgeKey); err != nil {
			s.mgr.AddLog("error", fmt.Sprintf("автообновление «%s»: %v", p.Name, err))
			continue
		}
		s.mgr.AddLog("info", fmt.Sprintf("подписка «%s» обновлена", p.Name))
		updated = true
	}
	if updated {
		s.mgr.Emit("core:profiles", nil)
	}
}

// notifyOnce shows a notice at most once per 24 hours per key.
func (s *CoreService) notifyOnce(key, title, body string) {
	s.noticeMu.Lock()
	if s.notices == nil {
		s.notices = make(map[string]time.Time)
	}
	if last, ok := s.notices[key]; ok && time.Since(last) < 24*time.Hour {
		s.noticeMu.Unlock()
		return
	}
	s.notices[key] = time.Now()
	s.noticeMu.Unlock()
	s.mgr.Emit("core:notice", Notice{Title: title, Body: body})
}

func (s *CoreService) checkProfileNotices(now time.Time) {
	for _, p := range s.mgr.Profiles() {
		if p.Expire > 0 {
			days := int((p.Expire - now.Unix()) / 86400)
			if days <= 3 {
				s.notifyOnce("expire:"+p.ID, "Подписка истекает", fmt.Sprintf("«%s»: осталось %d дн.", p.Name, max(days, 0)))
			}
		}
		if p.Total > 0 && p.Used >= p.Total*9/10 {
			percent := int(float64(p.Used) / float64(p.Total) * 100)
			s.notifyOnce("traffic:"+p.ID, "Лимит трафика", fmt.Sprintf("«%s»: использовано %d%%", p.Name, percent))
		}
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (s *CoreService) GetState() core.State { return s.mgr.State() }

func (s *CoreService) GetSettings() core.Settings { return s.mgr.Settings() }

func (s *CoreService) SaveSettings(patch core.Settings) (core.Settings, error) {
	if err := s.mgr.UpdateSettings(patch); err != nil {
		return s.mgr.Settings(), err
	}
	return s.mgr.Settings(), nil
}

func (s *CoreService) GetProfiles() []core.Profile { return s.mgr.Profiles() }

func (s *CoreService) GetActiveProfile() *core.Profile {
	p := s.mgr.ActiveProfile()
	if p == nil {
		return nil
	}
	for i := range p.Nodes {
		if p.Nodes[i].Country == "" && p.Nodes[i].Host != "" {
			p.Nodes[i].Country = core.LookupCountry(p.Nodes[i].Host)
		}
	}
	return p
}

func (s *CoreService) GetLogs() []core.LogEntry { return s.mgr.Logs() }

// ExportLogs saves the current in-memory core log buffer to a text file.
func (s *CoreService) ExportLogs() (string, error) {
	if s.app == nil {
		return "", fmt.Errorf("окно сохранения недоступно")
	}
	filename := "KARY-logs-" + time.Now().Format("20060102-150405") + ".txt"
	path, err := s.app.Dialog.SaveFile().
		SetMessage("Сохранить логи KARY").
		SetFilename(filename).
		AddFilter("Текстовые файлы", "*.txt").
		AttachToWindow(s.mainWin).
		PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}

	logs := s.mgr.Logs()
	var b strings.Builder
	fmt.Fprintf(&b, "KARY logs\nCore: sing-box %s\nExported: %s\nEntries: %d\n\n", s.mgr.State().CoreVersion, time.Now().Format(time.RFC3339), len(logs))
	for _, entry := range logs {
		fmt.Fprintf(&b, "%s\t%-5s\t%s\n", time.UnixMilli(entry.Time).Format(time.RFC3339), strings.ToUpper(entry.Level), entry.Message)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		return "", fmt.Errorf("сохранить логи: %w", err)
	}
	return path, nil
}

func (s *CoreService) Connect() error { return s.mgr.Start() }

func (s *CoreService) Disconnect() error { return s.mgr.Stop() }

func (s *CoreService) Toggle() (core.State, error) {
	if s.mgr.State().Running {
		return s.mgr.State(), s.mgr.Stop()
	}
	return s.mgr.State(), s.mgr.Start()
}

func (s *CoreService) SelectNode(tag string) error { return s.mgr.SelectNode(tag) }

func (s *CoreService) PingNodes() []core.Node {
	return s.mgr.PingAll("https://www.gstatic.com/generate_204")
}

func (s *CoreService) UseProfile(id string) error { return s.mgr.UseProfile(id) }

func (s *CoreService) RemoveProfile(id string) error { return s.mgr.RemoveProfile(id) }

func (s *CoreService) RenameProfile(id, name string) error { return s.mgr.RenameProfile(id, name) }

func (s *CoreService) ExportProfiles() (string, error) {
	profiles := s.mgr.Profiles()
	for i := range profiles {
		profiles[i].AgeKey = ""
		profiles[i].SubURL = ""
	}
	b, err := json.MarshalIndent(profiles, "", "  ")
	return string(b), err
}

func (s *CoreService) ImportProfiles(data string) (int, error) {
	var profiles []core.Profile
	if err := json.Unmarshal([]byte(data), &profiles); err != nil {
		return 0, fmt.Errorf("файл профилей: %w", err)
	}
	if len(profiles) == 0 || len(profiles) > 100 {
		return 0, fmt.Errorf("в файле должно быть от 1 до 100 профилей")
	}
	count := 0
	for _, p := range profiles {
		if len(p.Nodes) == 0 || len(p.Nodes) > 2000 {
			return count, fmt.Errorf("профиль %q содержит недопустимое число серверов", p.Name)
		}
		p.ID = newID()
		p.AgeKey = ""
		if p.Name == "" {
			p.Name = "Импортированный профиль"
		}
		p.SubURL = "" // exported files deliberately omit credentials and update URLs
		if err := s.mgr.SaveProfile(p); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

// ImportSubscription downloads a subscription URL and stores it as a profile.
func (s *CoreService) ImportSubscription(link, name, ageKey string) (core.Profile, error) {
	link = strings.TrimSpace(link)
	if core.IsCryptLink(link) {
		plain, err := core.DecryptCryptLink(link)
		if err != nil {
			return core.Profile{}, fmt.Errorf("зашифрованная ссылка: %w", err)
		}
		link = strings.TrimSpace(plain)
	}

	body, hdr, err := s.fetchSubscription(link)
	if err != nil {
		return core.Profile{}, err
	}
	nodes, rules, meta, err := core.ParseResponse(body, hdr, ageKey)
	if err != nil {
		return core.Profile{}, err
	}
	if name == "" {
		name = meta.Title
	}
	if name == "" {
		if u, err := url.Parse(link); err == nil {
			name = u.Host
		}
	}

	p := core.Profile{
		ID:             newID(),
		Name:           strings.TrimSpace(name),
		SubURL:         link,
		UpdatedAt:      time.Now().Unix(),
		Nodes:          nodes,
		Used:           meta.Used,
		Total:          meta.Total,
		Expire:         meta.Expire,
		UpdateInterval: meta.UpdateInterval,
		WebPage:        meta.WebPage,
		SupportURL:     meta.SupportURL,
		Description:    meta.Description,
		Rules:          rules,
		AgeKey:         ageKey,
	}
	if err := s.mgr.SaveProfile(p); err != nil {
		return core.Profile{}, err
	}
	return p, nil
}

// RefreshProfile re-downloads an existing subscription.
func (s *CoreService) RefreshProfile(id, ageKey string) (core.Profile, error) {
	return s.refreshProfile(id, ageKey)
}

func (s *CoreService) refreshProfile(id, ageKey string) (core.Profile, error) {
	var target *core.Profile
	for _, p := range s.mgr.Profiles() {
		if p.ID == id {
			cp := p
			target = &cp
			break
		}
	}
	if target == nil {
		return core.Profile{}, fmt.Errorf("подписка не найдена")
	}
	if target.SubURL == "" {
		return core.Profile{}, fmt.Errorf("это профиль без ссылки, обновлять нечего")
	}
	if ageKey == "" {
		ageKey = target.AgeKey
	}
	if err := s.backupProfile(*target); err != nil {
		return core.Profile{}, fmt.Errorf("резервная копия профиля: %w", err)
	}
	body, hdr, err := s.fetchSubscription(target.SubURL)
	if err != nil {
		return core.Profile{}, err
	}
	nodes, rules, meta, err := core.ParseResponse(body, hdr, ageKey)
	if err != nil {
		return core.Profile{}, err
	}
	target.Nodes = nodes
	target.UpdatedAt = time.Now().Unix()
	target.Used = meta.Used
	target.Total = meta.Total
	target.Expire = meta.Expire
	target.UpdateInterval = meta.UpdateInterval
	target.WebPage = meta.WebPage
	target.SupportURL = meta.SupportURL
	target.Description = meta.Description
	target.Rules = rules
	if ageKey != "" {
		target.AgeKey = ageKey
	}
	if err := s.mgr.SaveProfile(*target); err != nil {
		return core.Profile{}, err
	}
	return *target, nil
}

func (s *CoreService) backupProfile(p core.Profile) error {
	profiles := s.mgr.Profiles()
	for i := range profiles {
		if profiles[i].ID == p.ID {
			profiles[i] = p
		}
		profiles[i].AgeKey = ""
		profiles[i].SubURL = ""
	}
	b, err := json.MarshalIndent(profiles, "", "  ")
	if err != nil {
		return err
	}
	backupDir := filepath.Join(s.mgr.DataDir(), "backups")
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return err
	}
	name := fmt.Sprintf("profiles-%s-%d.json", p.ID, time.Now().Unix())
	return os.WriteFile(filepath.Join(backupDir, name), b, 0o600)
}

// ImportLinks accepts pasted share links (one per line) as a local profile.
func (s *CoreService) ImportLinks(text, name, ageKey string) (core.Profile, error) {
	trimmed := strings.TrimSpace(text)
	if core.IsCryptLink(trimmed) {
		return s.ImportSubscription(trimmed, name, ageKey)
	}
	nodes, err := core.ParseLinks(text)
	if err != nil {
		return core.Profile{}, err
	}
	if name == "" {
		name = "Вставленные ссылки"
	}
	p := core.Profile{
		ID:        newID(),
		Name:      name,
		UpdatedAt: time.Now().Unix(),
		Nodes:     nodes,
	}
	if err := s.mgr.SaveProfile(p); err != nil {
		return core.Profile{}, err
	}
	return p, nil
}

// WindowMinimise hides the window to the taskbar.
func (s *CoreService) WindowMinimise() {
	if w := application.Get().Window.Current(); w != nil {
		w.Minimise()
	}
}

// WindowToggleMaximise switches between maximised and normal.
func (s *CoreService) WindowToggleMaximise() {
	if w := application.Get().Window.Current(); w != nil {
		w.ToggleMaximise()
	}
}

// WindowClose quits the app.
func (s *CoreService) WindowClose() {
	if w := application.Get().Window.Current(); w != nil {
		w.Close()
	}
}

// AppInfo returns static metadata for the about screen.
func (s *CoreService) AppInfo() map[string]string {
	return map[string]string{
		"version":      AppVersion,
		"buildVersion": BuildVersion,
		"core":         coreVersion,
		"dataDir":      s.mgr.DataDir(),
		"corePath":     s.mgr.CorePath(),
		"engine":       "sing-box",
		"platform":     runtime.GOOS,
	}
}

var conflictingVPNProcesses = map[string]string{
	"happd":       "HAPP",
	"zapret":      "Zapret",
	"winws":       "Zapret",
	"goodbyedpi":  "GoodbyeDPI",
	"wireguard":   "WireGuard",
	"openvpn":     "OpenVPN",
	"clash":       "Clash",
	"clash-win64": "Clash",
	"clash-verge": "Clash Verge",
	"mihomo":      "Mihomo",
	"v2ray":       "V2Ray",
	"v2rayn":      "V2RayN",
	"xray":        "Xray",
	"nekoray":     "NekoRay",
	"sing-box":    "sing-box",
	"proxifier":   "Proxifier",
	"ccproxy":     "CCProxy",
}

var tasklistOutput = func() ([]byte, error) {
	cmd := exec.Command("tasklist", "/FO", "CSV", "/NH")
	core.HideWindow(cmd)
	return cmd.Output()
}

// ConflictingProcess is a detected VPN/proxy process the user can close.
type ConflictingProcess struct {
	Name string `json:"name"`
	Pid  int    `json:"pid"`
}

// ConflictingProcesses lists other VPN/proxy tools that may occupy ports,
// intercept traffic or otherwise interfere with KARY. Our own PID and the
// sing-box child started by KARY are excluded.
func (s *CoreService) ConflictingProcesses() []ConflictingProcess {
	out, err := tasklistOutput()
	if err != nil {
		return nil
	}
	return parseConflictingProcesses(out, s.protectedPIDs())
}

func (s *CoreService) protectedPIDs() map[int]bool {
	exclude := map[int]bool{os.Getpid(): true}
	if pid := s.mgr.CorePID(); pid > 0 {
		exclude[pid] = true
	}
	return exclude
}

var killProcessByPID = func(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return proc.Kill()
}

// KillConflictingProcesses terminates the selected PIDs. KARY itself and its
// own core are always protected even if the frontend sends them by mistake.
func (s *CoreService) KillConflictingProcesses(pids []int) []string {
	exclude := s.protectedPIDs()
	errs := make([]string, 0)
	for _, pid := range pids {
		if pid <= 0 || exclude[pid] {
			errs = append(errs, fmt.Sprintf("PID %d защищён", pid))
			continue
		}
		if err := killProcessByPID(pid); err != nil {
			errs = append(errs, fmt.Sprintf("PID %d: %v", pid, err))
		}
	}
	return errs
}

func parseConflictingProcesses(data []byte, exclude map[int]bool) []ConflictingProcess {
	records, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		return nil
	}
	seen := make(map[string]bool)
	out := make([]ConflictingProcess, 0)
	for _, rec := range records {
		if len(rec) < 2 {
			continue
		}
		pid, err := strconv.Atoi(strings.TrimSpace(rec[1]))
		if err != nil || pid <= 0 || exclude[pid] {
			continue
		}
		name := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(rec[0]), ".exe"))
		label, ok := conflictingVPNProcesses[name]
		if !ok && strings.HasSuffix(name, "x") {
			// Some builds run as happdX / winws2X.
			label, ok = conflictingVPNProcesses[strings.TrimSuffix(name, "x")]
		}
		if !ok || seen[label] {
			continue
		}
		seen[label] = true
		out = append(out, ConflictingProcess{Name: label, Pid: pid})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// downloadSubscription fetches a subscription URL. A non-zero proxyPort routes
// the request through the local core, which is how KARY reaches provider panels
// that are unreachable from the host network.
func downloadSubscription(link string, proxyPort int) ([]byte, http.Header, error) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, nil, fmt.Errorf("нужна http(s)-ссылка на подписку")
	}

	client := &http.Client{Timeout: 20 * time.Second}
	if proxyPort > 0 {
		if proxyURL, err := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", proxyPort)); err == nil {
			client.Transport = &http.Transport{Proxy: http.ProxyURL(proxyURL)}
		}
	}
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", "KARY/"+AppVersion+" (sing-box)")
	req.Header.Set("Accept", "*/*")

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("не удалось скачать подписку: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("сервер ответил %s", resp.Status)
	}
	const maxSubscriptionBytes = 8 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSubscriptionBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(body) > maxSubscriptionBytes {
		return nil, nil, fmt.Errorf("подписка превышает лимит 8 МБ")
	}
	return body, resp.Header, nil
}

// fetchSubscription downloads a subscription directly and retries through the
// running core when the direct attempt fails: provider panels are often blocked
// on the host network while the tunnel itself works.
func (s *CoreService) fetchSubscription(link string) ([]byte, http.Header, error) {
	body, hdr, err := downloadSubscription(link, 0)
	if err == nil {
		return body, hdr, nil
	}
	state := s.mgr.State()
	if !state.Running || state.MixedPort <= 0 {
		return nil, nil, err
	}
	body, hdr, retryErr := downloadSubscription(link, state.MixedPort)
	if retryErr != nil {
		return nil, nil, retryErr
	}
	s.mgr.AddLog("info", "подписка получена через туннель: прямое подключение не удалось")
	return body, hdr, nil
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type IPInfo struct {
	IP          string `json:"ip"`
	Country     string `json:"country"`
	CountryCode string `json:"countryCode"`
	City        string `json:"city"`
	ISP         string `json:"isp"`
	Source      string `json:"source"`
}

func (s *CoreService) proxyHTTPClient(timeout time.Duration) *http.Client {
	st := s.mgr.State()
	tr := &http.Transport{}
	if st.Running && st.MixedPort > 0 {
		if u, err := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", st.MixedPort)); err == nil {
			tr.Proxy = http.ProxyURL(u)
		}
	}
	return &http.Client{Timeout: timeout, Transport: tr}
}

// ListProcesses returns running executable names for the process-rule picker.
func (s *CoreService) ListProcesses() []string {
	if runtime.GOOS != "windows" {
		return []string{}
	}
	cmd := exec.Command("tasklist", "/FO", "CSV", "/NH")
	core.HideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return []string{}
	}
	rows, err := csv.NewReader(bytes.NewReader(out)).ReadAll()
	if err != nil {
		return []string{}
	}
	seen := make(map[string]bool)
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		name := strings.TrimSpace(row[0])
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) > 300 {
		names = names[:300]
	}
	return names
}

// CheckIP fetches the current public IP and location using 3 HTTPS providers
// with fallback. The first two return geo data, the last one only the address.
func (s *CoreService) CheckIP() (IPInfo, error) {
	client := s.proxyHTTPClient(6 * time.Second)
	var lastErr error

	// 1. ipwho.is
	if resp, err := client.Get("https://ipwho.is/"); err == nil {
		var res struct {
			Success     bool   `json:"success"`
			Message     string `json:"message"`
			IP          string `json:"ip"`
			Country     string `json:"country"`
			CountryCode string `json:"country_code"`
			City        string `json:"city"`
			Connection  struct {
				ISP string `json:"isp"`
			} `json:"connection"`
		}
		err = json.NewDecoder(resp.Body).Decode(&res)
		_ = resp.Body.Close()
		if err == nil && res.Success && res.IP != "" {
			return IPInfo{
				IP:          res.IP,
				Country:     res.Country,
				CountryCode: res.CountryCode,
				City:        res.City,
				ISP:         res.Connection.ISP,
				Source:      "ipwho.is",
			}, nil
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = fmt.Errorf("ipwho.is: %s", res.Message)
		}
	} else {
		lastErr = err
	}

	// 2. ipinfo.io
	if resp, err := client.Get("https://ipinfo.io/json"); err == nil {
		var res struct {
			IP      string `json:"ip"`
			Country string `json:"country"`
			City    string `json:"city"`
			Org     string `json:"org"`
		}
		err = json.NewDecoder(resp.Body).Decode(&res)
		_ = resp.Body.Close()
		if err == nil && res.IP != "" {
			return IPInfo{
				IP:          res.IP,
				Country:     res.Country,
				CountryCode: res.Country,
				City:        res.City,
				ISP:         res.Org,
				Source:      "ipinfo.io",
			}, nil
		}
		if err != nil {
			lastErr = err
		}
	} else {
		lastErr = err
	}

	// 3. api.ipify.org — address only, no geo data
	if resp, err := client.Get("https://api.ipify.org?format=json"); err == nil {
		var res struct {
			IP string `json:"ip"`
		}
		err = json.NewDecoder(resp.Body).Decode(&res)
		_ = resp.Body.Close()
		if err == nil && res.IP != "" {
			return IPInfo{IP: res.IP, Source: "ipify.org"}, nil
		}
		if err != nil {
			lastErr = err
		}
	} else {
		lastErr = err
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("не удалось определить IP")
	}
	return IPInfo{}, lastErr
}

type UpdateInfo struct {
	Available   bool   `json:"available"`
	Version     string `json:"version"`
	Notes       string `json:"notes"`
	DownloadURL string `json:"downloadUrl"`
	SHA256      string `json:"sha256"`
	Prerelease  bool   `json:"prerelease"`
}

// Notice is a non-blocking notification shown in the UI.
type Notice struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// CheckUpdate checks GitHub Releases for a newer version of KARY.
// When BetaChannel is enabled, pre-releases are also included.
func (s *CoreService) CheckUpdate() (UpdateInfo, error) {
	beta := s.mgr.Settings().BetaChannel
	endpoint := "https://api.github.com/repos/rxzsu/KARY/releases/latest"
	if beta {
		endpoint = "https://api.github.com/repos/rxzsu/KARY/releases?per_page=1"
	}

	client := s.proxyHTTPClient(8 * time.Second)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return UpdateInfo{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "KARY/"+AppVersion)

	resp, err := client.Do(req)
	if err != nil {
		return UpdateInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return UpdateInfo{}, fmt.Errorf("github api: %s", resp.Status)
	}

	type ghRelease struct {
		TagName    string `json:"tag_name"`
		Body       string `json:"body"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
			Digest             string `json:"digest"`
		} `json:"assets"`
	}

	var rel ghRelease
	if beta {
		var list []ghRelease
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			return UpdateInfo{}, err
		}
		if len(list) == 0 {
			return UpdateInfo{Available: false, Version: AppVersion}, nil
		}
		rel = list[0]
	} else {
		if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
			return UpdateInfo{}, err
		}
	}

	latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
	if latest == "" || !isNewerVersion(latest, AppVersion, beta) {
		return UpdateInfo{Available: false, Version: AppVersion}, nil
	}

	var dlURL, digest string
	for _, a := range rel.Assets {
		if strings.EqualFold(a.Name, "KARY-Setup.exe") {
			dlURL = a.BrowserDownloadURL
			digest = a.Digest
			break
		}
	}
	if dlURL != "" && !isValidSHA256(strings.TrimPrefix(strings.TrimSpace(digest), "sha256:")) {
		return UpdateInfo{}, fmt.Errorf("установщик релиза не содержит корректный SHA256")
	}

	info := UpdateInfo{
		Available:   dlURL != "",
		Version:     latest,
		Notes:       strings.TrimSpace(rel.Body),
		DownloadURL: dlURL,
		SHA256:      strings.TrimPrefix(strings.TrimSpace(digest), "sha256:"),
		Prerelease:  rel.Prerelease,
	}
	s.updateMu.Lock()
	s.latestUpdate = info
	s.updateMu.Unlock()
	return info, nil
}

func isValidSHA256(digest string) bool {
	digest = strings.TrimSpace(digest)
	if len(digest) != 64 {
		return false
	}
	for _, r := range digest {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

// isNewerVersion compares SemVer (X.Y.Z[-beta.N]) and legacy date-based
// (YYYY.MM.DD[-beta.N]) releases. Any valid SemVer release supersedes legacy
// date-based releases so existing users can upgrade seamlessly.
func isNewerVersion(latest, current string, allowPrerelease bool) bool {
	type parsedVersion struct {
		isSemver bool
		major    int
		minor    int
		patch    int
		date     time.Time
		beta     bool
		number   int
	}
	parse := func(raw string) (parsedVersion, bool) {
		v := strings.TrimPrefix(strings.TrimSpace(raw), "v")
		parts := strings.SplitN(v, "-beta.", 2)
		var parsed parsedVersion
		if len(parts) == 2 {
			if parts[1] == "" || strings.Contains(parts[1], "-") {
				return parsedVersion{}, false
			}
			n, err := strconv.Atoi(parts[1])
			if err != nil || n < 1 {
				return parsedVersion{}, false
			}
			parsed.beta, parsed.number = true, n
		}
		if date, err := time.Parse("2006.01.02", parts[0]); err == nil {
			parsed.date = date
			return parsed, true
		}
		nums := strings.Split(parts[0], ".")
		if len(nums) != 3 {
			return parsedVersion{}, false
		}
		major, err1 := strconv.Atoi(nums[0])
		minor, err2 := strconv.Atoi(nums[1])
		patch, err3 := strconv.Atoi(nums[2])
		if err1 != nil || err2 != nil || err3 != nil || major < 0 || minor < 0 || patch < 0 || major >= 2000 {
			return parsedVersion{}, false
		}
		parsed.isSemver = true
		parsed.major, parsed.minor, parsed.patch = major, minor, patch
		return parsed, true
	}
	l, ok := parse(latest)
	if !ok || (l.beta && !allowPrerelease) {
		return false
	}
	c, ok := parse(current)
	if !ok {
		return false
	}
	if l.isSemver && !c.isSemver {
		return true
	}
	if !l.isSemver && c.isSemver {
		return false
	}
	if l.isSemver {
		if l.major != c.major {
			return l.major > c.major
		}
		if l.minor != c.minor {
			return l.minor > c.minor
		}
		if l.patch != c.patch {
			return l.patch > c.patch
		}
		if l.beta && c.beta {
			return l.number > c.number
		}
		return !l.beta && c.beta
	}
	if l.date.After(c.date) {
		return true
	}
	if l.date.Before(c.date) {
		return false
	}
	if l.beta && c.beta {
		return l.number > c.number
	}
	if !l.beta && c.beta {
		return true
	}
	return l.beta && !c.beta
}

// UpdateProgress reports installer download progress to the UI.
type UpdateProgress struct {
	Loaded  int64   `json:"loaded"`
	Total   int64   `json:"total"`
	Percent float64 `json:"percent"`
}

func updateProgress(loaded, total int64) UpdateProgress {
	percent := -1.0
	if total > 0 {
		percent = float64(loaded) / float64(total) * 100
		if percent > 100 {
			percent = 100
		}
	}
	return UpdateProgress{Loaded: loaded, Total: total, Percent: percent}
}

type updateProgressWriter struct {
	dst    io.Writer
	total  int64
	loaded int64
	last   time.Time
	emit   func(UpdateProgress)
}

func (w *updateProgressWriter) Write(p []byte) (int, error) {
	n, err := w.dst.Write(p)
	w.loaded += int64(n)
	now := time.Now()
	if now.Sub(w.last) >= 100*time.Millisecond || err != nil {
		w.emit(updateProgress(w.loaded, w.total))
		w.last = now
	}
	return n, err
}

func (s *CoreService) expectedSHA256(downloadURL string) string {
	s.updateMu.RLock()
	defer s.updateMu.RUnlock()
	if s.latestUpdate.DownloadURL != downloadURL {
		return ""
	}
	digest := strings.ToLower(strings.TrimSpace(s.latestUpdate.SHA256))
	if len(digest) != 64 {
		return ""
	}
	for _, r := range digest {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return ""
		}
	}
	return digest
}

// ApplyUpdate downloads the installer from downloadURL, launches it, and quits the app.
func (s *CoreService) ApplyUpdate(downloadURL string) error {
	expected := s.expectedSHA256(downloadURL)
	if expected == "" {
		return fmt.Errorf("обновление не подтверждено: сначала проверьте доступный релиз с SHA256")
	}
	client := updateHTTPClient(s)
	parsed, err := url.Parse(downloadURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return fmt.Errorf("недопустимая ссылка обновления")
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" {
			return fmt.Errorf("перенаправление обновления должно использовать HTTPS")
		}
		if len(via) >= 5 {
			return fmt.Errorf("слишком много перенаправлений")
		}
		return nil
	}
	req, err := http.NewRequest(http.MethodGet, parsed.String(), nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ошибка скачивания: %s", resp.Status)
	}

	total := resp.ContentLength
	if total > 512<<20 {
		return fmt.Errorf("установщик превышает лимит 512 МБ")
	}
	s.mgr.Emit("core:update-progress", updateProgress(0, total))

	f, err := os.CreateTemp(os.TempDir(), "KARY-Setup-Update-*.exe")
	if err != nil {
		return err
	}
	tmpPath := f.Name()
	keepInstaller := false
	defer func() {
		if !keepInstaller {
			_ = os.Remove(tmpPath)
		}
	}()
	hasher := sha256.New()
	writer := &updateProgressWriter{
		dst:   io.MultiWriter(f, hasher),
		total: total,
		last:  time.Now(),
		emit: func(p UpdateProgress) {
			s.mgr.Emit("core:update-progress", p)
		},
	}
	if _, err := io.Copy(writer, io.LimitReader(resp.Body, (512<<20)+1)); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if writer.loaded > 512<<20 {
		return fmt.Errorf("установщик превышает лимит 512 МБ")
	}
	s.mgr.Emit("core:update-progress", updateProgress(writer.loaded, total))

	got := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(got, expected) {
		return fmt.Errorf("SHA256 обновления не совпал")
	}

	installer := exec.Command(tmpPath, "--wait-pid", strconv.Itoa(os.Getpid()))
	// This is a GUI executable. Do not apply CREATE_NO_WINDOW: it can prevent
	// Windows from creating the installer window when launched from the client.
	if err := installer.Start(); err != nil {
		return fmt.Errorf("не удалось запустить установщик обновления: %w", err)
	}
	keepInstaller = true // the installer owns this unique temp file and removes it after use
	s.QuitApp()
	return nil
}

// SpeedResult is the final result of a speed test. Speeds are in Mbps, jitter in ms.
type SpeedResult struct {
	Download float64 `json:"download"`
	Upload   float64 `json:"upload"`
	Jitter   float64 `json:"jitter"`
}

// SpeedProgress is emitted while the test runs so the UI can show live values.
type SpeedProgress struct {
	Phase    string  `json:"phase"` // download, upload, jitter or done
	Download float64 `json:"download"`
	Upload   float64 `json:"upload"`
	Jitter   float64 `json:"jitter"`
}

const (
	downloadTestURL = "https://speed.cloudflare.com/__down?bytes=20000000"
	uploadTestURL   = "https://speed.cloudflare.com/__up"
	latencyTestURL  = "https://speed.cloudflare.com/__down?bytes=0"
)

// SpeedTest measures download, upload and idle jitter through the active proxy.
func (s *CoreService) SpeedTest() (SpeedResult, error) {
	client := s.proxyHTTPClient(15 * time.Second)
	result := SpeedResult{}

	s.emitSpeed(SpeedProgress{Phase: "download"})
	down, err := measureDownload(client, downloadTestURL, func(mbps float64) {
		result.Download = mbps
		s.emitSpeed(SpeedProgress{Phase: "download", Download: mbps})
	})
	if err != nil {
		return result, fmt.Errorf("загрузка: %w", err)
	}
	result.Download = down

	s.emitSpeed(SpeedProgress{Phase: "upload", Download: down})
	up, err := measureUpload(client, uploadTestURL, 8<<20, func(mbps float64) {
		result.Upload = mbps
		s.emitSpeed(SpeedProgress{Phase: "upload", Download: down, Upload: mbps})
	})
	if err != nil {
		s.mgr.AddLog("warn", "спидтест выгрузки: "+err.Error())
	} else {
		result.Upload = up
	}

	s.emitSpeed(SpeedProgress{Phase: "jitter", Download: down, Upload: result.Upload})
	jitter, err := measureJitter(client, latencyTestURL, 10, func(ms float64) {
		result.Jitter = ms
		s.emitSpeed(SpeedProgress{Phase: "jitter", Download: down, Upload: result.Upload, Jitter: ms})
	})
	if err != nil {
		s.mgr.AddLog("warn", "спидтест джиттера: "+err.Error())
	} else {
		result.Jitter = jitter
	}

	s.emitSpeed(SpeedProgress{Phase: "done", Download: down, Upload: result.Upload, Jitter: result.Jitter})
	return result, nil
}

func (s *CoreService) emitSpeed(p SpeedProgress) {
	s.mgr.Emit("core:speedtest", p)
}

func measureDownload(client *http.Client, testURL string, progress func(float64)) (float64, error) {
	start := time.Now()
	resp, err := client.Get(testURL)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("сервер ответил %s", resp.Status)
	}

	buf := make([]byte, 64*1024)
	var total int64
	lastEmit := time.Now()
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			total += int64(n)
			if time.Since(lastEmit) >= 120*time.Millisecond {
				if mbps := mbpsSince(total, start); mbps > 0 && progress != nil {
					progress(mbps)
				}
				lastEmit = time.Now()
			}
		}
		if readErr == io.EOF || time.Since(start) >= 6*time.Second {
			break
		}
		if readErr != nil {
			return 0, readErr
		}
	}
	return mbpsSince(total, start), nil
}

type progressReader struct {
	src    io.Reader
	total  int64
	read   int64
	start  time.Time
	last   time.Time
	emit   func(float64)
	period time.Duration
}

func (r *progressReader) Read(p []byte) (int, error) {
	n, err := r.src.Read(p)
	if n <= 0 {
		return n, err
	}
	r.read += int64(n)
	now := time.Now()
	if now.Sub(r.last) >= r.period {
		if r.emit != nil && r.total > 0 {
			sec := now.Sub(r.start).Seconds()
			if sec > 0 {
				r.emit((float64(r.read) * 8) / (sec * 1_000_000))
			}
		}
		r.last = now
	}
	return n, err
}

func measureUpload(client *http.Client, testURL string, size int, progress func(float64)) (float64, error) {
	payload := make([]byte, size)
	start := time.Now()
	body := &progressReader{
		src:    bytes.NewReader(payload),
		total:  int64(size),
		start:  start,
		last:   start,
		period: 120 * time.Millisecond,
		emit:   progress,
	}
	req, err := http.NewRequest(http.MethodPost, testURL, body)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("сервер ответил %s", resp.Status)
	}
	return mbpsSince(int64(size), start), nil
}

// measureJitter follows Cloudflare's definition: the average distance between
// consecutive unloaded RTT samples to the download endpoint with bytes=0.
func measureJitter(client *http.Client, testURL string, samples int, progress func(float64)) (float64, error) {
	if samples < 2 {
		return 0, errors.New("нужно минимум два замера для джиттера")
	}
	rtts := make([]float64, 0, samples)
	// The first request also pays for TCP/TLS setup. Drop it so jitter reflects
	// variation on the established connection, like Cloudflare's own test.
	for i := 0; i <= samples; i++ {
		start := time.Now()
		resp, err := client.Get(testURL)
		if err != nil {
			return 0, err
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return 0, fmt.Errorf("сервер ответил %s", resp.Status)
		}
		if i > 0 {
			rtts = append(rtts, float64(time.Since(start).Microseconds())/1000)
		}
	}
	jitter := averageJitter(rtts)
	if progress != nil {
		progress(jitter)
	}
	return jitter, nil
}

func averageJitter(samples []float64) float64 {
	if len(samples) < 2 {
		return 0
	}
	var sum float64
	for i := 1; i < len(samples); i++ {
		sum += math.Abs(samples[i] - samples[i-1])
	}
	return sum / float64(len(samples)-1)
}

func mbpsSince(bytes int64, start time.Time) float64 {
	sec := time.Since(start).Seconds()
	if sec <= 0 {
		sec = 0.001
	}
	return (float64(bytes) * 8) / (sec * 1_000_000)
}
