package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type Settings struct {
	BackendURL      string   `json:"backend_url"`
	IntervalSeconds int      `json:"interval_seconds"`
	AutoStart       bool     `json:"auto_start"`
	NotifyOnRisk    bool     `json:"notify_on_risk"`
	MaskIP          bool     `json:"mask_ip"`
	Theme           string   `json:"theme"`          // "system" | "light" | "dark"
	Language        string   `json:"language"`       // "zh" | "zh-TW" | "en" | "ja" | "ko"
	WindowOpacity   int      `json:"window_opacity"` // panel opacity %, 30-100 (slider)
	ClashAPI        string   `json:"clash_api"`
	ClashSecret     string   `json:"clash_secret"`
	TrustedIP       string   `json:"trusted_ip"`
	TrustedCountry  string   `json:"trusted_country"` // country code of TrustedIP when it was locked
	AutoKillSwitch  bool     `json:"auto_kill_switch"`
	AutoSwitchNode  bool     `json:"auto_switch_node"`
	BackupNode      string   `json:"backup_node"`
	MinHealthScore  int      `json:"min_health_score"` // 80 (strict) | 65 (standard) | 50 (relaxed)
	CheckIPv6Leak   bool     `json:"check_ipv6_leak"`
	AllowedRegions  []string `json:"allowed_regions"` // empty = any region
	CheckAISplit    bool     `json:"check_ai_split"`
	CheckLocalDNS   bool     `json:"check_local_dns"`
	AutoFlushDNS    bool     `json:"auto_flush_dns"`
	CheckEnvProxy   bool     `json:"check_env_proxy"`
	CheckTimezone   bool     `json:"check_timezone"`
	StrictNativeIP  bool     `json:"strict_native_ip"`
	CheckProxyHdr   bool     `json:"check_proxy_header"`
	AuthToken       string   `json:"auth_token"`
	UserEmail       string   `json:"user_email"`
	Nickname        string   `json:"nickname"` // display name / username
	AITags          []string `json:"ai_tags"`  // favourite AI vendors (display only)
}

func DefaultSettings() Settings {
	return Settings{
		BackendURL:      "https://ip.workstudioai.top",
		IntervalSeconds: 30,
		AutoStart:       false,
		NotifyOnRisk:    true,
		MaskIP:          false,
		Theme:           "system",
		WindowOpacity:   85,
		Language:        "zh",
		ClashAPI:        "http://127.0.0.1:9090",
		ClashSecret:     "",
		MinHealthScore:  65,
		CheckIPv6Leak:   true,
		AllowedRegions:  []string{},
		CheckAISplit:    false,
		CheckLocalDNS:   true,
		AutoFlushDNS:    true,
		CheckEnvProxy:   false,
		CheckTimezone:   false,
		StrictNativeIP:  false,
		CheckProxyHdr:   true,
	}
}

type Store struct {
	mu       sync.RWMutex
	path     string
	settings Settings
}

func NewStore() *Store {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	cfgDir := filepath.Join(dir, "PrismIP-Mini")
	_ = os.MkdirAll(cfgDir, 0o755)
	s := &Store{
		path:     filepath.Join(cfgDir, "config.json"),
		settings: DefaultSettings(),
	}
	s.load()
	return s
}

// NewStoreAt opens a store backed by an explicit file (used by tests).
func NewStoreAt(path string) *Store {
	s := &Store{path: path, settings: DefaultSettings()}
	s.load()
	return s
}

func (s *Store) load() {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return
	}
	cfg := DefaultSettings()
	if err := json.Unmarshal(data, &cfg); err == nil {
		if cfg.IntervalSeconds < 10 {
			cfg.IntervalSeconds = 10
		}
		if cfg.BackendURL == "" {
			cfg.BackendURL = "https://ip.workstudioai.top"
		}
		if cfg.Theme != "light" && cfg.Theme != "dark" && cfg.Theme != "system" {
			cfg.Theme = "system"
		}
		if cfg.MinHealthScore < 40 || cfg.MinHealthScore > 95 {
			cfg.MinHealthScore = 65
		}
		cfg.WindowOpacity = normOpacity(cfg.WindowOpacity)
		cfg.Language = NormLanguage(cfg.Language)
		cfg.Language = NormLanguage(cfg.Language)
		if cfg.AllowedRegions == nil {
			cfg.AllowedRegions = []string{}
		}
		s.settings = cfg
	}
}

func (s *Store) Get() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings
}

func (s *Store) Save(cfg Settings) error {
	if cfg.IntervalSeconds < 10 {
		cfg.IntervalSeconds = 10
	}
	if cfg.BackendURL == "" {
		cfg.BackendURL = "https://ip.workstudioai.top"
	}
	if cfg.Theme != "light" && cfg.Theme != "dark" && cfg.Theme != "system" {
		cfg.Theme = "system"
	}
	if cfg.MinHealthScore < 40 || cfg.MinHealthScore > 95 {
		cfg.MinHealthScore = 65
	}
	cfg.WindowOpacity = normOpacity(cfg.WindowOpacity)
	if cfg.AllowedRegions == nil {
		cfg.AllowedRegions = []string{}
	}
	s.mu.Lock()
	s.settings = cfg
	s.mu.Unlock()

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

// normOpacity keeps the window opacity inside the slider range (30-100%); 0 or junk -> 85.
func normOpacity(v int) int {
	switch {
	case v <= 0:
		return 85
	case v < 30:
		return 30
	case v > 100:
		return 100
	}
	return v
}

// NormLanguage keeps the UI language on a supported code; anything else falls back to "zh".
func NormLanguage(lang string) string {
	switch lang {
	case "zh", "zh-TW", "en", "ja", "ko":
		return lang
	}
	return "zh"
}

// UsesChinese reports whether Go-side texts (notifications, guard messages) should be Chinese.
// Those texts exist in Chinese and English only; Japanese and Korean users get English.
func UsesChinese(lang string) bool {
	return lang == "zh" || lang == "zh-TW"
}
