package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"prism-mini/internal/config"
	"prism-mini/internal/guard"
	"prism-mini/internal/tray"
)

// testApp wires an App to a throwaway config file and a fake backend. ctx stays nil so no
// background sync, window or autostart side effects happen.
func testApp(t *testing.T, h http.HandlerFunc) *App {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	store := config.NewStoreAt(filepath.Join(t.TempDir(), "config.json"))
	cfg := store.Get()
	cfg.BackendURL = srv.URL
	cfg.ClashAPI = "" // skip controller probing
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	return &App{cfgStore: store, trayMgr: tray.NewManager(), guardEng: guard.NewEngine(), stopCh: make(chan struct{})}
}

func readJSON(t *testing.T, r *http.Request) map[string]any {
	var m map[string]any
	_ = json.NewDecoder(r.Body).Decode(&m)
	return m
}

func TestLoginWithUsername(t *testing.T) {
	var got map[string]any
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		got = readJSON(t, r)
		_, _ = w.Write([]byte(`{"token":"tok","user":{"email":"zoe@example.com","nickname":"zoe"}}`))
	})
	cfg, err := a.AuthLogin("zoe", "secret1")
	if err != nil {
		t.Fatal(err)
	}
	if got["username"] != "zoe" || got["password"] != "secret1" {
		t.Fatalf("request body = %v", got)
	}
	if cfg.AuthToken != "tok" || cfg.UserEmail != "zoe@example.com" || cfg.Nickname != "zoe" {
		t.Fatalf("session = %+v", cfg)
	}
}

func TestLoginErrorDetail(t *testing.T) {
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"detail":"邮箱或密码错误"}`))
	})
	if _, err := a.AuthLogin("a@b.co", "x"); err == nil || err.Error() != "邮箱或密码错误" {
		t.Fatalf("err = %v", err)
	}
}

func TestProfileRoundTrip(t *testing.T) {
	var patched map[string]any
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.Method {
		case "GET":
			_, _ = w.Write([]byte(`{"user":{"email":"zoe@example.com","nickname":"zoe","ai_tags":["claude"]}}`))
		case "PATCH":
			patched = readJSON(t, r)
			_, _ = w.Write([]byte(`{"email":"zoe@example.com","nickname":"Zoe","ai_tags":["claude","deepseek"]}`))
		}
	})
	cfg := a.cfgStore.Get()
	cfg.AuthToken = "tok"
	_ = a.cfgStore.Save(cfg)

	p, err := a.GetProfile()
	if err != nil || !p.Synced || p.Nickname != "zoe" || len(p.AITags) != 1 {
		t.Fatalf("GetProfile = %+v, %v", p, err)
	}
	p, err = a.UpdateProfile(" Zoe ", "", []string{"claude", "deepseek", "claude", ""})
	if err != nil || !p.Synced {
		t.Fatalf("UpdateProfile = %+v, %v", p, err)
	}
	if tags, _ := patched["ai_tags"].([]any); len(tags) != 2 {
		t.Fatalf("tags should be de-duplicated before sending: %v", patched)
	}
	if a.cfgStore.Get().Nickname != "Zoe" {
		t.Fatalf("server value not adopted: %+v", a.cfgStore.Get())
	}
}

func TestProfileWithoutServerSupport(t *testing.T) {
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	cfg := a.cfgStore.Get()
	cfg.AuthToken = "tok"
	_ = a.cfgStore.Save(cfg)

	p, err := a.UpdateProfile("zoe", "zoe@example.com", []string{"openai"})
	if err != nil || p.Synced || p.Notice == "" {
		t.Fatalf("want local save with a notice, got %+v, %v", p, err)
	}
	if got := a.cfgStore.Get(); got.Nickname != "zoe" || len(got.AITags) != 1 {
		t.Fatalf("not kept locally: %+v", got)
	}
	err = a.ChangePassword("old123", "new123")
	if err == nil || !strings.Contains(err.Error(), "暂未开放") {
		t.Fatalf("password change on a server without the endpoint: %v", err)
	}
}

func TestExpiredSessionIsCleared(t *testing.T) {
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	cfg := a.cfgStore.Get()
	cfg.AuthToken = "stale"
	_ = a.cfgStore.Save(cfg)
	if _, err := a.GetProfile(); err == nil {
		t.Fatal("want an error for an expired session")
	}
	if a.cfgStore.Get().AuthToken != "" {
		t.Fatal("expired token should be cleared")
	}
}

func TestChangePasswordValidation(t *testing.T) {
	calls := 0
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		got := readJSON(t, r)
		if got["old_password"] != "old123" || got["new_password"] != "new456" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	})
	cfg := a.cfgStore.Get()
	cfg.AuthToken = "tok"
	_ = a.cfgStore.Save(cfg)
	if err := a.ChangePassword("old123", "123"); err == nil {
		t.Fatal("short password must be rejected locally")
	}
	if err := a.ChangePassword("old123", "old123"); err == nil {
		t.Fatal("unchanged password must be rejected locally")
	}
	if calls != 0 {
		t.Fatalf("invalid input must not reach the server (%d calls)", calls)
	}
	if err := a.ChangePassword("old123", "new456"); err != nil {
		t.Fatal(err)
	}
}

func TestDetailText(t *testing.T) {
	var d any
	_ = json.Unmarshal([]byte(`[{"msg":"field required"},{"msg":"too short"}]`), &d)
	if got := detailText(d); got != "field required; too short" {
		t.Fatalf("detailText = %q", got)
	}
}
