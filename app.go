package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"prism-mini/internal/autostart"
	"prism-mini/internal/clash"
	"prism-mini/internal/config"
	"prism-mini/internal/guard"
	"prism-mini/internal/probes"
	"prism-mini/internal/proxy"
	"prism-mini/internal/tray"
)

type App struct {
	ctx        context.Context
	cfgStore   *config.Store
	trayMgr    *tray.Manager
	guardEng   *guard.Engine
	mu         sync.RWMutex
	lastReport probes.AuditReport
	syncing    bool
	visible    bool
	stopCh     chan struct{}
	quitting   bool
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
		OnToggle: a.ToggleWindow,
		OnSync:   func() { go a.SyncNow() },
		OnWeb:    a.OpenWebDashboard,
		OnQuit:   a.QuitApp,
	})

	// Initial sync immediately on launch + periodic background sync
	go a.SyncNow()
	go a.backgroundLoop()
}

func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	if a.quitting {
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
	a.trayMgr.Quit()
}

func (a *App) ToggleWindow() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	vis := a.visible
	a.visible = !vis
	a.mu.Unlock()

	if vis {
		wruntime.WindowHide(a.ctx)
	} else {
		wruntime.WindowShow(a.ctx)
		wruntime.WindowUnminimise(a.ctx)
	}
}

func (a *App) ShowWindow() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	a.visible = true
	a.mu.Unlock()
	wruntime.WindowUnminimise(a.ctx)
	wruntime.WindowShow(a.ctx)
	wruntime.WindowSetAlwaysOnTop(a.ctx, true)
	wruntime.WindowSetAlwaysOnTop(a.ctx, false)
}

func (a *App) HideWindow() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	a.visible = false
	a.mu.Unlock()
	wruntime.WindowHide(a.ctx)
}

func (a *App) MinimizeWindow() {
	if a.ctx == nil {
		return
	}
	wruntime.WindowMinimise(a.ctx)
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

func (a *App) OpenExternal(url string) {
	if a.ctx == nil || url == "" {
		return
	}
	wruntime.BrowserOpenURL(a.ctx, url)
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
	a.mu.RUnlock()

	if cfg.TrustedIP != "" {
		cfg.TrustedIP = ""
	} else if curIP != "" {
		cfg.TrustedIP = curIP
	}
	return a.SaveSettings(cfg)
}

func (a *App) effectiveClashAPI(cfg config.Settings) string {
	a.mu.RLock()
	detected := a.lastReport.Proxy.ClashAPI
	a.mu.RUnlock()
	if detected != "" {
		return detected
	}
	return cfg.ClashAPI
}

func (a *App) SwitchSafeNodeNow() (string, error) {
	cfg := a.cfgStore.Get()
	ctrl := clash.New(a.effectiveClashAPI(cfg), cfg.ClashSecret)
	node, err := ctrl.SwitchToSafeNode(cfg.BackupNode)
	if err != nil {
		return "", err
	}
	go func() {
		time.Sleep(1500 * time.Millisecond)
		a.SyncNow()
	}()
	return node, nil
}

func (a *App) KillConnectionsNow() error {
	cfg := a.cfgStore.Get()
	ctrl := clash.New(a.effectiveClashAPI(cfg), cfg.ClashSecret)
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
	cfg := a.cfgStore.Get()
	if strings.TrimSpace(cfg.AuthToken) == "" {
		rep := probes.AuditReport{
			OK:           false,
			AuthRequired: true,
			Error:        "请先使用邮箱注册或登录账号",
		}
		if a.ctx != nil {
			wruntime.EventsEmit(a.ctx, "prism:report", rep)
		}
		return rep
	}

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

	pStatus := proxy.Detect(cfg.ClashAPI, cfg.ClashSecret)
	report := probes.RunFullAudit(cfg.BackendURL, cfg.AuthToken, pStatus)
	if report.AuthRequired {
		cfg.AuthToken = ""
		_ = a.cfgStore.Save(cfg)
	}

	a.mu.Lock()
	a.lastReport = report
	a.syncing = false
	a.mu.Unlock()

	// Run Active Defense Engine (IP drift, CN/HK drop, DNS/UDP leak, dirty IP -> Toast / Kill Switch / Auto Switch)
	guardSt, needResync := a.guardEng.Evaluate(cfg, report)

	// Update native tray icon color & tooltip
	if report.OK {
		cc, _ := report.Geo["country_code"].(string)
		grade := report.Grade
		if guardSt.Level == "critical" {
			grade = "high_risk"
		}
		label := fmt.Sprintf("状态: %d分 · %s (%s)", report.HealthScore, report.ExitIP, cc)
		tip := fmt.Sprintf("LumaIP · %s (%s) · 健康分 %d", report.ExitIP, cc, report.HealthScore)
		a.trayMgr.UpdateStatus(grade, tip, label)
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
