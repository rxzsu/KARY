package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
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
}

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
	if err := cmd.Start(); err != nil {
		return err
	}
	s.QuitApp()
	return nil
}

func NewCoreService(mgr *core.Manager) *CoreService {
	return &CoreService{mgr: mgr}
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

// ImportSubscription downloads a subscription URL and stores it as a profile.
func (s *CoreService) ImportSubscription(link, name, ageKey string) (core.Profile, error) {
	link = strings.TrimSpace(link)
	if core.IsHappLink(link) {
		plain, err := core.DecryptHappLink(link)
		if err != nil {
			return core.Profile{}, fmt.Errorf("happ-ссылка: %w", err)
		}
		link = strings.TrimSpace(plain)
	}

	body, hdr, err := fetchSubscription(link)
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
	body, hdr, err := fetchSubscription(target.SubURL)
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
	target.Rules = rules
	if ageKey != "" {
		target.AgeKey = ageKey
	}
	if err := s.mgr.SaveProfile(*target); err != nil {
		return core.Profile{}, err
	}
	return *target, nil
}

// ImportLinks accepts pasted share links (one per line) as a local profile.
func (s *CoreService) ImportLinks(text, name, ageKey string) (core.Profile, error) {
	trimmed := strings.TrimSpace(text)
	if core.IsHappLink(trimmed) {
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
		"core":        coreVersion,
		"dataDir":     s.mgr.DataDir(),
		"corePath":    s.mgr.CorePath(),
		"engine":      "sing-box",
		"platform":    "windows",
	}
}

func fetchSubscription(link string) ([]byte, http.Header, error) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, nil, fmt.Errorf("нужна http(s)-ссылка на подписку")
	}

	client := &http.Client{Timeout: 20 * time.Second}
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
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, nil, err
	}
	return body, resp.Header, nil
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

// CheckIP fetches the current public IP and location using 3 providers with fallback.
func (s *CoreService) CheckIP() (IPInfo, error) {
	client := s.proxyHTTPClient(6 * time.Second)
	var lastErr error

	// 1. ip-api.com
	if resp, err := client.Get("http://ip-api.com/json/?fields=status,message,query,countryCode,country,city,isp"); err == nil {
		var res struct {
			Status      string `json:"status"`
			Message     string `json:"message"`
			Query       string `json:"query"`
			CountryCode string `json:"countryCode"`
			Country     string `json:"country"`
			City        string `json:"city"`
			ISP         string `json:"isp"`
		}
		err = json.NewDecoder(resp.Body).Decode(&res)
		_ = resp.Body.Close()
		if err == nil && res.Status == "success" && res.Query != "" {
			return IPInfo{
				IP:          res.Query,
				Country:     res.Country,
				CountryCode: res.CountryCode,
				City:        res.City,
				ISP:         res.ISP,
				Source:      "ip-api.com",
			}, nil
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = fmt.Errorf("ip-api: %s", res.Message)
		}
	} else {
		lastErr = err
	}

	// 2. ipwho.is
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

	// 3. ipinfo.io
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
	Prerelease  bool   `json:"prerelease"`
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
	if latest == "" || !isNewerVersion(latest, AppVersion) {
		return UpdateInfo{Available: false, Version: AppVersion}, nil
	}

	var dlURL string
	for _, a := range rel.Assets {
		if strings.EqualFold(a.Name, "KARY-Setup.exe") {
			dlURL = a.BrowserDownloadURL
			break
		}
	}
	if dlURL == "" && len(rel.Assets) > 0 {
		dlURL = rel.Assets[0].BrowserDownloadURL
	}

	return UpdateInfo{
		Available:   dlURL != "",
		Version:     latest,
		Notes:       strings.TrimSpace(rel.Body),
		DownloadURL: dlURL,
		Prerelease:  rel.Prerelease,
	}, nil
}

// isNewerVersion compares versions like "2026.12.03" and "2026.12.03-beta.8".
func isNewerVersion(latest, current string) bool {
	if latest == current {
		return false
	}
	parse := func(v string) (datePart string, isBeta bool, betaNum int) {
		v = strings.TrimPrefix(strings.TrimSpace(v), "v")
		if idx := strings.Index(v, "-beta."); idx != -1 {
			datePart = v[:idx]
			isBeta = true
			fmt.Sscanf(v[idx+6:], "%d", &betaNum)
			return
		}
		if idx := strings.Index(v, "-"); idx != -1 {
			datePart = v[:idx]
			isBeta = true
			return
		}
		return v, false, 0
	}
	lDate, lBeta, lNum := parse(latest)
	cDate, cBeta, cNum := parse(current)
	if lDate != cDate {
		return lDate > cDate
	}
	if lBeta && cBeta {
		return lNum > cNum
	}
	// If same date: beta.N is newer than base date only if user explicitly switched to beta,
	// while base date without beta is considered older than beta.N.
	return lBeta && !cBeta
}

// ApplyUpdate downloads the installer from downloadURL, launches it, and quits the app.
func (s *CoreService) ApplyUpdate(downloadURL string) error {
	if downloadURL == "" {
		return fmt.Errorf("пустая ссылка на обновление")
	}
	client := s.proxyHTTPClient(60 * time.Second)
	resp, err := client.Get(downloadURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ошибка скачивания: %s", resp.Status)
	}

	tmpPath := filepath.Join(os.TempDir(), "KARY-Setup-Update.exe")
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		_ = f.Close()
		return err
	}
	_ = f.Close()

	if err := exec.Command(tmpPath).Start(); err != nil {
		return err
	}
	s.QuitApp()
	return nil
}

// SpeedTest downloads a test payload (through the VPN when running), emits live Mbps progress, and returns final Mbps.
func (s *CoreService) SpeedTest() (float64, error) {
	client := s.proxyHTTPClient(12 * time.Second)
	start := time.Now()
	resp, err := client.Get("https://speed.cloudflare.com/__down?bytes=20000000")
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	buf := make([]byte, 64*1024)
	var total int64
	lastEmit := time.Now()
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			total += int64(n)
			if time.Since(lastEmit) >= 120*time.Millisecond {
				sec := time.Since(start).Seconds()
				if sec > 0 {
					mbps := (float64(total) * 8) / (sec * 1_000_000)
					s.mgr.Emit("core:speedtest", mbps)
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
	sec := time.Since(start).Seconds()
	if sec <= 0 {
		sec = 0.001
	}
	mbps := (float64(total) * 8) / (sec * 1_000_000)
	s.mgr.Emit("core:speedtest", mbps)
	return mbps, nil
}
