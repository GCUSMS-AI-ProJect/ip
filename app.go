package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	goruntime "runtime"
	"strings"
	"sync"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"prism-mini/internal/autostart"
	"prism-mini/internal/clash"
	"prism-mini/internal/config"
	"prism-mini/internal/guard"
	"prism-mini/internal/hotkey"
	"prism-mini/internal/hygiene"
	"prism-mini/internal/probes"
	"prism-mini/internal/proxy"
	"prism-mini/internal/tray"
)

const AppVersion = "1.3.0"

type PureNodeResult struct {
	Node      string `json:"node"`
	LatencyMs int    `json:"latency_ms"`
}

type ClashNodeList struct {
	Ready bool     `json:"ready"`
	Group string   `json:"group"`
	Now   string   `json:"now"`
	Nodes []string `json:"nodes"`
}

type UpdateInfo struct {
	HasUpdate      bool   `json:"has_update"`
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	ReleaseURL     string `json:"release_url"`
	Error          string `json:"error,omitempty"`
}

type App struct {
	ctx          context.Context
	cfgStore     *config.Store
	trayMgr      *tray.Manager
	guardEng     *guard.Engine
	hotkeyLst    *hotkey.Listener
	mu           sync.RWMutex
	lastReport   probes.AuditReport
	syncing      bool
	visible      bool
	pinnedTop    bool
	lastToggleAt time.Time
	stopCh       chan struct{}
	quitting     bool
}

func NewApp() *App {
	return &App{
		cfgStore: config.NewStore(),
		trayMgr:  tray.NewManager(),
		guardEng: guard.NewEngine(),
		visible:  true,
		stopCh:   make(chan struct{}),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Sync autostart state from OS
	cfg := a.cfgStore.Get()
	cfg.AutoStart = autostart.IsEnabled()
	_ = a.cfgStore.Save(cfg)

	a.trayMgr.Start(tray.Callbacks{
		OnShow:   a.ShowWindow,
		OnToggle: a.ToggleWindow,
		OnSync:   func() { go a.SyncNow() },
		OnWeb:    a.OpenWebDashboard,
		OnQuit:   a.QuitApp,
		Lang:     cfg.Language,
	})
	a.hotkeyLst = hotkey.Start(a.ToggleWindow)

	// Initial sync immediately on launch + periodic background sync
	go a.SyncNow()
	go a.backgroundLoop()
}

func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	// macOS: the red close button already hides the whole app (Wails HideWindowOnClose), so this
	// hook only runs for a real quit (Cmd+Q / app menu). There is no tray there, so blocking it
	// would leave LumaIP impossible to quit.
	if a.quitting || goruntime.GOOS == "darwin" {
		return false
	}
	a.mu.Lock()
	a.visible = false
	a.mu.Unlock()
	wruntime.WindowHide(ctx)
	return true
}

func (a *App) shutdown(ctx context.Context) {
	select {
	case <-a.stopCh:
	default:
		close(a.stopCh)
	}
	if a.hotkeyLst != nil {
		a.hotkeyLst.Stop()
	}
	a.trayMgr.Quit()
}

func (a *App) ToggleWindow() {
	if a.ctx == nil {
		return
	}
	now := time.Now()
	a.mu.Lock()
	if now.Sub(a.lastToggleAt) < 300*time.Millisecond {
		a.mu.Unlock()
		return
	}
	a.lastToggleAt = now
	vis := a.visible
	a.mu.Unlock()

	if !vis || wruntime.WindowIsMinimised(a.ctx) {
		a.ShowWindow()
	} else {
		a.HideWindow()
	}
}

func (a *App) ShowWindow() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	a.visible = true
	pinned := a.pinnedTop
	a.mu.Unlock()

	if goruntime.GOOS == "darwin" {
		wruntime.Show(a.ctx) // undo an app-level Hide
	}
	wruntime.WindowShow(a.ctx)
	wruntime.WindowUnminimise(a.ctx)
	wruntime.WindowSetAlwaysOnTop(a.ctx, true)
	if !pinned {
		wruntime.WindowSetAlwaysOnTop(a.ctx, false)
	}
}

func (a *App) HideWindow() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	a.visible = false
	a.mu.Unlock()
	if goruntime.GOOS == "darwin" {
		// Hide the app (like Cmd+H) rather than just the window: clicking the Dock icon then
		// brings it back. A merely hidden window has no way back on macOS (no tray, no hotkey).
		wruntime.Hide(a.ctx)
		return
	}
	wruntime.WindowHide(a.ctx)
}

func (a *App) MinimizeWindow() {
	if a.ctx == nil {
		return
	}
	wruntime.WindowMinimise(a.ctx)
}

func (a *App) ToggleAlwaysOnTop() bool {
	if a.ctx == nil {
		return false
	}
	a.mu.Lock()
	a.pinnedTop = !a.pinnedTop
	next := a.pinnedTop
	a.mu.Unlock()
	wruntime.WindowSetAlwaysOnTop(a.ctx, next)
	return next
}

func (a *App) GetDefenseHistory() []guard.Event {
	return a.guardEng.GetHistory()
}

func (a *App) ClearDefenseHistory() {
	a.guardEng.ClearHistory()
}

func (a *App) effectiveClash(cfg config.Settings) (string, string) {
	a.mu.RLock()
	api := a.lastReport.Proxy.ClashAPI
	sec := a.lastReport.Proxy.ClashSecret
	a.mu.RUnlock()
	if api != "" {
		return api, sec
	}
	st := proxy.Detect(cfg.ClashAPI, cfg.ClashSecret)
	if st.ClashDetected && st.ClashAPI != "" {
		return st.ClashAPI, st.ClashSecret
	}
	return cfg.ClashAPI, cfg.ClashSecret
}

func (a *App) GetClashNodes() ClashNodeList {
	cfg := a.cfgStore.Get()
	api, sec := a.effectiveClash(cfg)
	if api == "" {
		return ClashNodeList{Ready: false}
	}
	ctrl := clash.New(api, sec)
	grp, err := ctrl.GetPrimaryGroup()
	if err != nil || grp == nil {
		return ClashNodeList{Ready: false}
	}
	return ClashNodeList{
		Ready: true,
		Group: grp.Name,
		Now:   grp.Now,
		Nodes: grp.Nodes,
	}
}

func (a *App) SelectClashNode(node string) (string, error) {
	node = strings.TrimSpace(node)
	if node == "" {
		return "", errors.New("节点名不能为空")
	}
	cfg := a.cfgStore.Get()
	api, sec := a.effectiveClash(cfg)
	ctrl := clash.New(api, sec)
	grp, err := ctrl.GetPrimaryGroup()
	if err != nil {
		return "", err
	}
	if err := ctrl.SwitchNode(grp.Name, node); err != nil {
		return "", err
	}
	if cfg.AutoFlushDNS {
		_ = hygiene.FlushDNSCache()
	}
	a.guardEng.RecordEvent("info", "已手动切换节点至 "+node)
	go func() {
		time.Sleep(1200 * time.Millisecond)
		a.SyncNow()
	}()
	return node, nil
}

func (a *App) FlushDNSCacheNow() error {
	if err := hygiene.FlushDNSCache(); err != nil {
		return err
	}
	a.guardEng.RecordEvent("info", "已手动清理本机 DNS 解析缓存")
	return nil
}

func (a *App) PickPurestClashNode() (PureNodeResult, error) {
	cfg := a.cfgStore.Get()
	api, sec := a.effectiveClash(cfg)
	if api == "" {
		return PureNodeResult{}, errors.New("未检测到 Clash / Mihomo 控制器")
	}
	ctrl := clash.New(api, sec)
	node, ms, err := ctrl.PickPurestNode()
	if err != nil {
		return PureNodeResult{}, err
	}
	if cfg.AutoFlushDNS {
		_ = hygiene.FlushDNSCache()
	}
	a.guardEng.RecordEvent("info", fmt.Sprintf("已自动优选最纯净节点: %s (%dms)", node, ms))
	go func() {
		time.Sleep(1200 * time.Millisecond)
		a.SyncNow()
	}()
	return PureNodeResult{Node: node, LatencyMs: ms}, nil
}

func (a *App) CheckForUpdate() UpdateInfo {
	info := UpdateInfo{
		CurrentVersion: "v" + AppVersion,
		ReleaseURL:     "https://github.com/GCUSMS-AI-ProJect/ip/releases/latest",
	}
	cfg := a.cfgStore.Get()
	pStatus := proxy.Detect(cfg.ClashAPI, cfg.ClashSecret)
	clients := []*http.Client{
		proxy.BuildHTTPClient(pStatus, 4500*time.Millisecond),
		{Timeout: 4500 * time.Millisecond},
	}
	var resp *http.Response
	var err error
	for _, c := range clients {
		req, rerr := http.NewRequest("GET", "https://api.github.com/repos/GCUSMS-AI-ProJect/ip/releases/latest", nil)
		if rerr != nil {
			err = rerr
			continue
		}
		req.Header.Set("User-Agent", "LumaIP/"+AppVersion)
		req.Header.Set("Accept", "application/vnd.github+json")
		resp, err = c.Do(req)
		if err == nil && resp != nil && resp.StatusCode == 200 {
			break
		}
		if resp != nil {
			resp.Body.Close()
			resp = nil
		}
	}
	if err != nil || resp == nil {
		info.Error = "暂无法连接 GitHub 检查更新"
		return info
	}
	defer resp.Body.Close()

	var rel struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil || rel.TagName == "" {
		info.Error = "解析版本信息失败"
		return info
	}
	info.LatestVersion = rel.TagName
	if rel.HTMLURL != "" {
		info.ReleaseURL = rel.HTMLURL
	}
	info.HasUpdate = isNewerVersion(rel.TagName, AppVersion)
	return info
}

func isNewerVersion(latest, current string) bool {
	parse := func(v string) [3]int {
		v = strings.TrimPrefix(strings.TrimSpace(v), "v")
		parts := strings.Split(v, ".")
		var out [3]int
		for i := 0; i < 3 && i < len(parts); i++ {
			n := 0
			for _, ch := range parts[i] {
				if ch >= '0' && ch <= '9' {
					n = n*10 + int(ch-'0')
				} else {
					break
				}
			}
			out[i] = n
		}
		return out
	}
	a, b := parse(latest), parse(current)
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func (a *App) QuitApp() {
	a.quitting = true
	a.trayMgr.Quit()
	if a.ctx != nil {
		wruntime.Quit(a.ctx)
	}
}

func (a *App) OpenWebDashboard() {
	if a.ctx == nil {
		return
	}
	url := a.cfgStore.Get().BackendURL
	if url == "" {
		url = "https://ip.workstudioai.top"
	}
	wruntime.BrowserOpenURL(a.ctx, url)
}

// OpenExternal only opens http(s) links, so a compromised page cannot launch
// file://, custom protocol handlers or local executables via the binding.
func (a *App) OpenExternal(rawURL string) {
	if a.ctx == nil || !isSafeExternalURL(rawURL) {
		return
	}
	wruntime.BrowserOpenURL(a.ctx, rawURL)
}

func isSafeExternalURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http"
}

func (a *App) CopyText(text string) error {
	if a.ctx == nil {
		return nil
	}
	return wruntime.ClipboardSetText(a.ctx, text)
}

func (a *App) GetSettings() config.Settings {
	return a.cfgStore.Get()
}

func (a *App) SaveSettings(cfg config.Settings) (config.Settings, error) {
	if err := autostart.SetEnabled(cfg.AutoStart); err != nil {
		cfg.AutoStart = autostart.IsEnabled()
	}
	if err := a.cfgStore.Save(cfg); err != nil {
		return a.cfgStore.Get(), err
	}
	a.trayMgr.SetLanguage(cfg.Language)
	return a.cfgStore.Get(), nil
}

func (a *App) GetLastReport() probes.AuditReport {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.lastReport
}

func (a *App) GetGuardStatus() guard.Status {
	return a.guardEng.GetStatus()
}

func (a *App) ToggleLockTrustedIP() (config.Settings, error) {
	cfg := a.cfgStore.Get()
	a.mu.RLock()
	curIP := a.lastReport.ExitIP
	curCC, _ := a.lastReport.Geo["country_code"].(string)
	a.mu.RUnlock()

	if cfg.TrustedIP != "" {
		cfg.TrustedIP = ""
		cfg.TrustedCountry = ""
	} else if curIP != "" {
		cfg.TrustedIP = curIP
		cfg.TrustedCountry = strings.ToUpper(strings.TrimSpace(curCC))
	}
	return a.SaveSettings(cfg)
}

func (a *App) SwitchSafeNodeNow() (string, error) {
	cfg := a.cfgStore.Get()
	api, sec := a.effectiveClash(cfg)
	ctrl := clash.New(api, sec)
	node, err := ctrl.SwitchToSafeNode(cfg.BackupNode)
	if err != nil {
		return "", err
	}
	if cfg.AutoFlushDNS {
		_ = hygiene.FlushDNSCache()
	}
	go func() {
		time.Sleep(1500 * time.Millisecond)
		a.SyncNow()
	}()
	return node, nil
}

func (a *App) KillConnectionsNow() error {
	cfg := a.cfgStore.Get()
	api, sec := a.effectiveClash(cfg)
	ctrl := clash.New(api, sec)
	return ctrl.CloseAllConnections()
}

func (a *App) doAuthRequest(endpoint string, bodyMap map[string]string) (config.Settings, error) {
	cfg := a.cfgStore.Get()
	base := strings.TrimRight(cfg.BackendURL, "/")
	if base == "" {
		base = "https://ip.workstudioai.top"
	}
	raw, _ := json.Marshal(bodyMap)
	pStatus := proxy.Detect(cfg.ClashAPI, cfg.ClashSecret)
	clients := []*http.Client{
		proxy.BuildHTTPClient(pStatus, 6*time.Second),
		{Timeout: 6 * time.Second},
	}

	var resp *http.Response
	var reqErr error
	for _, c := range clients {
		req, err := http.NewRequest("POST", base+endpoint, bytes.NewReader(raw))
		if err != nil {
			reqErr = err
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "LumaIP/1.0")
		resp, reqErr = c.Do(req)
		if reqErr == nil && resp != nil {
			break
		}
	}
	if reqErr != nil || resp == nil {
		return cfg, errors.New("无法连接服务器，请检查网络后重试")
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	var parsed struct {
		Token  string `json:"token"`
		Detail string `json:"detail"`
		User   struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	_ = json.Unmarshal(respBytes, &parsed)

	if resp.StatusCode != 200 || parsed.Token == "" {
		if parsed.Detail != "" {
			return cfg, errors.New(parsed.Detail)
		}
		return cfg, fmt.Errorf("认证失败 (HTTP %d)", resp.StatusCode)
	}

	cfg.AuthToken = parsed.Token
	cfg.UserEmail = parsed.User.Email
	if cfg.UserEmail == "" {
		cfg.UserEmail = strings.TrimSpace(bodyMap["email"])
	}
	saved, err := a.SaveSettings(cfg)
	if err != nil {
		return cfg, err
	}
	go a.SyncNow()
	return saved, nil
}

func (a *App) AuthRegister(email, password, nickname string) (config.Settings, error) {
	email = strings.TrimSpace(email)
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return a.cfgStore.Get(), errors.New("请输入有效的邮箱地址")
	}
	if len(password) < 6 {
		return a.cfgStore.Get(), errors.New("密码长度至少 6 位")
	}
	return a.doAuthRequest("/api/auth/register", map[string]string{
		"email":    email,
		"password": password,
		"nickname": strings.TrimSpace(nickname),
	})
}

func (a *App) AuthLogin(email, password string) (config.Settings, error) {
	email = strings.TrimSpace(email)
	if !strings.Contains(email, "@") {
		return a.cfgStore.Get(), errors.New("请输入有效的邮箱地址")
	}
	if password == "" {
		return a.cfgStore.Get(), errors.New("请输入登录密码")
	}
	return a.doAuthRequest("/api/auth/login", map[string]string{
		"email":    email,
		"password": password,
	})
}

func (a *App) AuthLogout() (config.Settings, error) {
	cfg := a.cfgStore.Get()
	cfg.AuthToken = ""
	cfg.UserEmail = ""
	return a.SaveSettings(cfg)
}

func (a *App) SyncNow() probes.AuditReport {
	a.mu.Lock()
	if a.syncing {
		rep := a.lastReport
		a.mu.Unlock()
		return rep
	}
	a.syncing = true
	a.mu.Unlock()

	if a.ctx != nil {
		wruntime.EventsEmit(a.ctx, "prism:syncing", true)
	}

	cfg := a.cfgStore.Get()
	pStatus := proxy.Detect(cfg.ClashAPI, cfg.ClashSecret)
	report := probes.RunFullAudit(cfg.BackendURL, cfg.AuthToken, cfg.Language, pStatus)

	a.mu.Lock()
	a.lastReport = report
	a.syncing = false
	a.mu.Unlock()

	// Run Active Defense Engine (IP drift, CN/HK drop, DNS/UDP leak, dirty IP -> Toast / Kill Switch / Auto Switch)
	guardSt, needResync := a.guardEng.Evaluate(cfg, report)

	// Update native tray icon color & tooltip
	en := cfg.Language == "en"
	if report.OK {
		cc, _ := report.Geo["country_code"].(string)
		grade := report.Grade
		if guardSt.Level == "critical" {
			grade = "high_risk"
		}
		var label, tip string
		if report.Mode == probes.ModeLocal {
			// No purity score without the cloud verdict: show IP + country only (idle-blue icon).
			if grade != "high_risk" {
				grade = "local"
			}
			if en {
				label = fmt.Sprintf("Local check · %s (%s)", report.ExitIP, cc)
				tip = fmt.Sprintf("LumaIP · %s (%s) · local check", report.ExitIP, cc)
			} else {
				label = fmt.Sprintf("本地检测 · %s (%s)", report.ExitIP, cc)
				tip = fmt.Sprintf("LumaIP · %s (%s) · 本地检测", report.ExitIP, cc)
			}
		} else if en {
			label = fmt.Sprintf("Score %d · %s (%s)", report.HealthScore, report.ExitIP, cc)
			tip = fmt.Sprintf("LumaIP · %s (%s) · score %d", report.ExitIP, cc, report.HealthScore)
		} else {
			label = fmt.Sprintf("状态: %d分 · %s (%s)", report.HealthScore, report.ExitIP, cc)
			tip = fmt.Sprintf("LumaIP · %s (%s) · 健康分 %d", report.ExitIP, cc, report.HealthScore)
		}
		a.trayMgr.UpdateStatus(grade, tip, label)
	} else if en {
		a.trayMgr.UpdateStatus("high_risk", "LumaIP · Check failed", "Check failed, please check the network")
	} else {
		a.trayMgr.UpdateStatus("high_risk", "LumaIP · 检测异常", "检测异常，请检查网络")
	}

	if a.ctx != nil {
		wruntime.EventsEmit(a.ctx, "prism:syncing", false)
		wruntime.EventsEmit(a.ctx, "prism:report", report)
		wruntime.EventsEmit(a.ctx, "prism:guard", guardSt)
	}
	if needResync {
		go func() {
			time.Sleep(1800 * time.Millisecond)
			a.SyncNow()
		}()
	}
	return report
}

func (a *App) backgroundLoop() {
	for {
		sec := a.cfgStore.Get().IntervalSeconds
		if sec < 10 {
			sec = 30
		}
		select {
		case <-a.stopCh:
			return
		case <-time.After(time.Duration(sec) * time.Second):
			a.SyncNow()
		}
	}
}
