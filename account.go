package main

// Account: sign-in / sign-up, profile and password, all backed by the LumaIP server.
//
// Backend contract used here (implemented by the isp FastAPI server, app/main.py; login accepts
// a nickname only when it matches exactly one account):
//
//	POST  /api/auth/register  {email, password, nickname}         -> {token, user:{email, nickname}}
//	POST  /api/auth/login     {email | username, password}        -> {token, user:{email, nickname}}
//	GET   /api/auth/me        (Bearer token)                      -> {user:{email, nickname, ai_tags}} or the user object itself
//	PATCH /api/auth/me        {nickname, email, ai_tags}          -> same shape as GET
//	POST  /api/auth/password  {old_password, new_password}        -> 200 on success
//
// Errors are read from FastAPI-style {"detail": "..."}. 401 on an authed call means the token
// expired: the local session is cleared. 404/405 means the server has not shipped that endpoint
// yet: profile edits are kept locally and the UI says so, password changes report it.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"prism-mini/internal/config"
	"prism-mini/internal/proxy"
)

const (
	pathRegister = "/api/auth/register"
	pathLogin    = "/api/auth/login"
	pathMe       = "/api/auth/me"
	pathPassword = "/api/auth/password"
)

// Profile is what the account page shows.
type Profile struct {
	Email    string   `json:"email"`
	Nickname string   `json:"nickname"`
	AITags   []string `json:"ai_tags"`
	Synced   bool     `json:"synced"`           // true when the data came from / reached the server
	Notice   string   `json:"notice,omitempty"` // e.g. "saved locally, server sync unavailable"
}

type apiUser struct {
	Email    string   `json:"email"`
	Nickname string   `json:"nickname"`
	Username string   `json:"username"`
	AITags   []string `json:"ai_tags"`
}

type apiResponse struct {
	Token  string  `json:"token"`
	Detail any     `json:"detail"` // string, or FastAPI validation list
	User   apiUser `json:"user"`
	apiUser
}

var errEndpointMissing = errors.New("endpoint not available")

func (a *App) tr(zh, en string) string {
	if config.UsesChinese(a.cfgStore.Get().Language) {
		return zh
	}
	return en
}

// apiCall sends a JSON request to the backend (through the proxy first, then direct, like the
// audit call) and decodes the response. It returns the HTTP status for callers that care.
func (a *App) apiCall(method, path string, body any, authed bool) (int, apiResponse, error) {
	cfg := a.cfgStore.Get()
	base := strings.TrimRight(cfg.BackendURL, "/")
	if base == "" {
		base = "https://ip.workstudioai.top"
	}
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	pStatus := proxy.Detect(cfg.ClashAPI, cfg.ClashSecret)
	clients := []*http.Client{
		proxy.BuildHTTPClient(pStatus, 8*time.Second),
		{Timeout: 8 * time.Second},
	}

	var resp *http.Response
	var reqErr error
	for _, c := range clients {
		req, err := http.NewRequest(method, base+path, bytes.NewReader(raw))
		if err != nil {
			reqErr = err
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "LumaIP/"+AppVersion)
		if authed && cfg.AuthToken != "" {
			req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.AuthToken))
		}
		resp, reqErr = c.Do(req)
		if reqErr == nil && resp != nil {
			break
		}
	}
	if reqErr != nil || resp == nil {
		return 0, apiResponse{}, errors.New(a.tr("无法连接服务器，请检查网络后重试", "Cannot reach the server, please check your network"))
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	var parsed apiResponse
	_ = json.Unmarshal(data, &parsed)
	// Accept both {user:{...}} and a bare user object.
	if parsed.User.Email == "" && parsed.User.Nickname == "" && parsed.User.Username == "" && parsed.User.AITags == nil {
		parsed.User = parsed.apiUser
	}

	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed:
		return resp.StatusCode, parsed, errEndpointMissing
	case resp.StatusCode == http.StatusUnauthorized && authed:
		a.clearSession()
		return resp.StatusCode, parsed, errors.New(a.tr("登录已过期，请重新登录", "Session expired, please sign in again"))
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		if msg := detailText(parsed.Detail); msg != "" {
			return resp.StatusCode, parsed, errors.New(msg)
		}
		return resp.StatusCode, parsed, fmt.Errorf(a.tr("请求失败 (HTTP %d)", "Request failed (HTTP %d)"), resp.StatusCode)
	}
	return resp.StatusCode, parsed, nil
}

// detailText flattens FastAPI's detail (a string, or a list of {msg}) into one message.
func detailText(d any) string {
	switch v := d.(type) {
	case string:
		return v
	case []any:
		var parts []string
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				if s, ok := m["msg"].(string); ok {
					parts = append(parts, s)
				}
			}
		}
		return strings.Join(parts, "; ")
	}
	return ""
}

func (a *App) clearSession() {
	cfg := a.cfgStore.Get()
	cfg.AuthToken = ""
	_ = a.cfgStore.Save(cfg)
}

func nicknameOf(u apiUser) string {
	if u.Nickname != "" {
		return u.Nickname
	}
	return u.Username
}

func (a *App) finishAuth(resp apiResponse, fallbackEmail, fallbackNick string) (config.Settings, error) {
	if resp.Token == "" {
		return a.cfgStore.Get(), errors.New(a.tr("认证失败，请稍后重试", "Authentication failed, please try again"))
	}
	cfg := a.cfgStore.Get()
	cfg.AuthToken = resp.Token
	cfg.UserEmail = firstNonEmpty(resp.User.Email, fallbackEmail)
	cfg.Nickname = firstNonEmpty(nicknameOf(resp.User), fallbackNick)
	if resp.User.AITags != nil {
		cfg.AITags = resp.User.AITags
	}
	// Only the session changes here: save directly (SaveSettings would also rewrite autostart).
	if err := a.cfgStore.Save(cfg); err != nil {
		return cfg, err
	}
	if a.ctx != nil {
		go a.SyncNow()
	}
	return a.cfgStore.Get(), nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func validEmail(s string) bool {
	at := strings.Index(s, "@")
	return at > 0 && strings.Contains(s[at:], ".") && !strings.ContainsAny(s, " \t")
}

// AuthRegister creates an account: username (nickname, optional), email and password.
func (a *App) AuthRegister(email, password, nickname string) (config.Settings, error) {
	email = strings.TrimSpace(email)
	nickname = strings.TrimSpace(nickname)
	if !validEmail(email) {
		return a.cfgStore.Get(), errors.New(a.tr("请输入有效的邮箱地址", "Please enter a valid email"))
	}
	if len(password) < 6 {
		return a.cfgStore.Get(), errors.New(a.tr("密码长度至少 6 位", "Password must be at least 6 characters"))
	}
	_, resp, err := a.apiCall("POST", pathRegister, map[string]string{
		"email": email, "password": password, "nickname": nickname,
	}, false)
	if err != nil {
		return a.cfgStore.Get(), a.missingAs(err, "注册", "Sign-up")
	}
	return a.finishAuth(resp, email, nickname)
}

// AuthLogin signs in with an email or a username.
func (a *App) AuthLogin(account, password string) (config.Settings, error) {
	account = strings.TrimSpace(account)
	if account == "" {
		return a.cfgStore.Get(), errors.New(a.tr("请输入用户名或邮箱", "Please enter your username or email"))
	}
	if password == "" {
		return a.cfgStore.Get(), errors.New(a.tr("请输入登录密码", "Please enter your password"))
	}
	body := map[string]string{"password": password}
	email := ""
	if strings.Contains(account, "@") {
		body["email"] = account
		email = account
	} else {
		body["username"] = account
		body["email"] = account // servers that only know "email" still get the identifier
	}
	_, resp, err := a.apiCall("POST", pathLogin, body, false)
	if err != nil {
		return a.cfgStore.Get(), a.missingAs(err, "登录", "Sign-in")
	}
	nick := ""
	if email == "" {
		nick = account
	}
	return a.finishAuth(resp, email, nick)
}

func (a *App) AuthLogout() (config.Settings, error) {
	cfg := a.cfgStore.Get()
	cfg.AuthToken = ""
	cfg.UserEmail = ""
	cfg.Nickname = ""
	cfg.AITags = nil
	if err := a.cfgStore.Save(cfg); err != nil {
		return cfg, err
	}
	return a.cfgStore.Get(), nil
}

func (a *App) missingAs(err error, zhWhat, enWhat string) error {
	if errors.Is(err, errEndpointMissing) {
		return errors.New(a.tr("服务器暂未开放"+zhWhat+"接口", enWhat+" is not available on the server yet"))
	}
	return err
}

func (a *App) localProfile(notice string) Profile {
	cfg := a.cfgStore.Get()
	tags := cfg.AITags
	if tags == nil {
		tags = []string{}
	}
	return Profile{Email: cfg.UserEmail, Nickname: cfg.Nickname, AITags: tags, Notice: notice}
}

// GetProfile refreshes the profile from the server, falling back to the locally cached copy.
func (a *App) GetProfile() (Profile, error) {
	if a.cfgStore.Get().AuthToken == "" {
		return a.localProfile(""), errors.New(a.tr("请先登录", "Please sign in first"))
	}
	_, resp, err := a.apiCall("GET", pathMe, nil, true)
	if err != nil {
		if errors.Is(err, errEndpointMissing) {
			return a.localProfile(""), nil
		}
		if a.cfgStore.Get().AuthToken == "" { // 401: session cleared
			return a.localProfile(""), err
		}
		return a.localProfile(a.tr("暂时无法同步，显示本机保存的资料", "Could not sync; showing the locally saved profile")), nil
	}
	cfg := a.cfgStore.Get()
	cfg.UserEmail = firstNonEmpty(resp.User.Email, cfg.UserEmail)
	cfg.Nickname = firstNonEmpty(nicknameOf(resp.User), cfg.Nickname)
	if resp.User.AITags != nil {
		cfg.AITags = resp.User.AITags
	}
	_ = a.cfgStore.Save(cfg)
	p := a.localProfile("")
	p.Synced = true
	return p, nil
}

// UpdateProfile saves nickname, email and favourite AI tags. Always kept locally; synced to the
// server when it supports PATCH /api/auth/me.
func (a *App) UpdateProfile(nickname, email string, tags []string) (Profile, error) {
	nickname = strings.TrimSpace(nickname)
	email = strings.TrimSpace(email)
	if email != "" && !validEmail(email) {
		return a.localProfile(""), errors.New(a.tr("请输入有效的邮箱地址", "Please enter a valid email"))
	}
	if len([]rune(nickname)) > 32 {
		return a.localProfile(""), errors.New(a.tr("用户名最多 32 个字符", "Username can be at most 32 characters"))
	}
	clean := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t != "" && !seen[t] && len(clean) < 16 {
			seen[t] = true
			clean = append(clean, t)
		}
	}

	cfg := a.cfgStore.Get()
	if cfg.AuthToken == "" {
		return a.localProfile(""), errors.New(a.tr("请先登录", "Please sign in first"))
	}
	cfg.Nickname, cfg.UserEmail, cfg.AITags = nickname, firstNonEmpty(email, cfg.UserEmail), clean
	if err := a.cfgStore.Save(cfg); err != nil {
		return a.localProfile(""), err
	}

	_, resp, err := a.apiCall("PATCH", pathMe, map[string]any{
		"nickname": nickname, "email": email, "ai_tags": clean,
	}, true)
	if err != nil {
		if errors.Is(err, errEndpointMissing) {
			return a.localProfile(a.tr("已保存在本机（服务器暂未开放资料同步）", "Saved on this device (server profile sync not available yet)")), nil
		}
		if a.cfgStore.Get().AuthToken == "" {
			return a.localProfile(""), err
		}
		return a.localProfile(""), err
	}
	// Server may normalise values (e.g. lower-case email): adopt what it returns.
	cfg = a.cfgStore.Get()
	cfg.UserEmail = firstNonEmpty(resp.User.Email, cfg.UserEmail)
	cfg.Nickname = firstNonEmpty(nicknameOf(resp.User), cfg.Nickname)
	if resp.User.AITags != nil {
		cfg.AITags = resp.User.AITags
	}
	_ = a.cfgStore.Save(cfg)
	p := a.localProfile("")
	p.Synced = true
	return p, nil
}

// ChangePassword sets a new password on the server (requires the current one).
func (a *App) ChangePassword(oldPassword, newPassword string) error {
	if a.cfgStore.Get().AuthToken == "" {
		return errors.New(a.tr("请先登录", "Please sign in first"))
	}
	if oldPassword == "" {
		return errors.New(a.tr("请输入当前密码", "Please enter your current password"))
	}
	if len(newPassword) < 6 {
		return errors.New(a.tr("新密码至少 6 位", "New password must be at least 6 characters"))
	}
	if newPassword == oldPassword {
		return errors.New(a.tr("新密码不能与当前密码相同", "New password must differ from the current one"))
	}
	_, _, err := a.apiCall("POST", pathPassword, map[string]string{
		"old_password": oldPassword, "new_password": newPassword,
	}, true)
	if err != nil {
		return a.missingAs(err, "修改密码", "Password change")
	}
	return nil
}
