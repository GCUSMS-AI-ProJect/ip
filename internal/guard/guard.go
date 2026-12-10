package guard

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"prism-mini/internal/clash"
	"prism-mini/internal/config"
	"prism-mini/internal/notify"
	"prism-mini/internal/probes"
)

type Status struct {
	Level        string   `json:"level"`      // "safe" | "warn" | "critical"
	Headline     string   `json:"headline"`   // Short status line
	TrustedIP    string   `json:"trusted_ip"` // Locked IP if any
	IPDrifted    bool     `json:"ip_drifted"` // True if exit IP changed or violated trusted lock
	PreviousIP   string   `json:"previous_ip"`
	Triggers     []string `json:"triggers"`      // Precise reasons (CN drop, DNS leak, UDP leak, dirty IP, drift)
	Kinds        []string `json:"kinds"`         // Stable id per trigger (same order), e.g. "ip_lock", "dns_leak"
	Primary      string   `json:"primary"`       // Kind of the headline trigger, for a short UI title
	ActionsTaken []string `json:"actions_taken"` // Active interventions executed (kill-switch, auto-switch, toast)
	ClashReady   bool     `json:"clash_ready"`
	UpdatedAt    string   `json:"updated_at"`
}

type Event struct {
	Time    string `json:"time"`
	Level   string `json:"level"` // "info" | "warn" | "critical"
	Summary string `json:"summary"`
}

const (
	// An unchanged alert (same level + same set of trigger kinds) is re-sent at most this often.
	alertRepeatInterval = 30 * time.Minute
	// The environment must stay trigger-free this long before an identical alert counts as new again,
	// so a flapping node does not re-alert every probe cycle.
	alertResetAfterClear = 2 * time.Minute
	// Auto kill-switch / node-switch cooldown starts here and doubles after every intervention
	// that fails to clear the critical state, up to autoActMaxCooldown.
	autoActBaseCooldown = 45 * time.Second
	autoActMaxCooldown  = 30 * time.Minute
)

type Engine struct {
	mu           sync.Mutex
	lastExitIP   string
	lastCountry  string
	lastStatus   Status
	history      []Event
	lastEventKey string
	lastEventAt  time.Time

	// Alert de-duplication keyed on trigger kinds (not message text, which embeds changing IPs).
	lastAlertKey string
	lastAlertAt  time.Time
	clearSince   time.Time // first probe with no triggers in the current quiet streak

	// Auto-intervention back-off.
	lastAutoActAt time.Time
	autoActStreak int
	calmSince     time.Time // first non-critical probe in the current calm streak

	// Country observed while the exit IP matched the trusted lock (for configs locked before
	// TrustedCountry was stored).
	trustedIP      string
	trustedCountry string

	notifier func(title, message string)
	now      func() time.Time
}

func NewEngine() *Engine {
	return &Engine{
		lastStatus: Status{Level: "safe", Headline: "主动防御待命"},
		history:    make([]Event, 0, 20),
		notifier:   notify.Send,
		now:        time.Now,
	}
}

func autoActCooldown(streak int) time.Duration {
	d := autoActBaseCooldown
	for i := 0; i < streak && d < autoActMaxCooldown; i++ {
		d *= 2
	}
	if d > autoActMaxCooldown {
		d = autoActMaxCooldown
	}
	return d
}

func (e *Engine) GetStatus() Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.lastStatus
}

func (e *Engine) GetHistory() []Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]Event, len(e.history))
	copy(out, e.history)
	return out
}

func (e *Engine) ClearHistory() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.history = e.history[:0]
}

func (e *Engine) RecordEvent(level, summary string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.recordLocked(level, summary, e.now())
}

func (e *Engine) recordLocked(level, summary string, now time.Time) {
	key := level + "|" + summary
	if key == e.lastEventKey && now.Sub(e.lastEventAt) < 60*time.Second {
		return
	}
	ev := Event{
		Time:    now.Format("15:04:05"),
		Level:   level,
		Summary: summary,
	}
	e.history = append([]Event{ev}, e.history...)
	if len(e.history) > 20 {
		e.history = e.history[:20]
	}
	e.lastEventKey = key
	e.lastEventAt = now
}

// Evaluate analyzes the latest probe report, detects domestic/airport/VPS risks,
// and executes configured active interventions (Toast alert, Kill Switch, Auto Node Switch).
func (e *Engine) Evaluate(cfg config.Settings, r probes.AuditReport) (Status, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	now := e.now()
	en := !config.UsesChinese(cfg.Language)
	L := func(zh, enText string) string {
		if en {
			return enText
		}
		return zh
	}
	st := Status{
		Level:      "safe",
		TrustedIP:  cfg.TrustedIP,
		PreviousIP: e.lastExitIP,
		ClashReady: r.Proxy.ClashDetected,
		UpdatedAt:  now.Format("15:04:05"),
	}

	if !r.OK {
		st.Level = "warn"
		st.Headline = L("网络探测异常，暂无法验证安全性", "Network check failed; safety cannot be verified")
		e.lastStatus = st
		return st, false
	}

	cc := strings.ToUpper(fmt.Sprint(r.Geo["country_code"]))
	if cc == "<NIL>" {
		cc = ""
	}

	var triggers []string
	var kinds []string // stable identifiers for de-duplicating alerts
	add := func(kind, msg string) {
		kinds = append(kinds, kind)
		triggers = append(triggers, msg)
	}
	critical := false
	critIdx := -1
	addCrit := func(kind, msg string) {
		if !critical {
			critical = true
			critIdx = len(triggers)
		}
		add(kind, msg)
	}

	// Remember which country the locked IP lives in.
	if cfg.TrustedIP != e.trustedIP {
		e.trustedIP = cfg.TrustedIP
		e.trustedCountry = ""
	}
	if cfg.TrustedIP != "" && r.ExitIP == cfg.TrustedIP && cc != "" {
		e.trustedCountry = cc
	}
	lockCountry := strings.ToUpper(strings.TrimSpace(cfg.TrustedCountry))
	if lockCountry == "" {
		lockCountry = e.trustedCountry
	}

	// 1. Check trusted IP lock or unexpected IP drift.
	// Leaving the locked IP inside the same country is a notice (airports rotate IPs routinely);
	// only a cross-country departure is treated as high risk.
	if cfg.TrustedIP != "" && r.ExitIP != "" && r.ExitIP != cfg.TrustedIP {
		st.IPDrifted = true
		if lockCountry != "" && cc != "" && cc != lockCountry {
			addCrit("ip_lock_country", fmt.Sprintf(L("出口跨国偏离锁定地址（%s %s → %s %s）", "Exit left the locked IP for another country (%s %s → %s %s)"), lockCountry, cfg.TrustedIP, cc, r.ExitIP))
		} else {
			add("ip_lock", fmt.Sprintf(L("出口 IP 偏离锁定地址（%s → %s），如新 IP 可用可重新固定", "Exit IP differs from the locked one (%s → %s); re-pin it if the new IP is fine"), cfg.TrustedIP, r.ExitIP))
		}
	} else if cfg.TrustedIP == "" && e.lastExitIP != "" && r.ExitIP != "" && r.ExitIP != e.lastExitIP {
		// With a lock set, the lock is the reference: returning to it is good news, not a jump.
		st.IPDrifted = true
		if e.lastCountry != "" && cc != "" && cc != e.lastCountry {
			addCrit("ip_jump_country", fmt.Sprintf(L("检测到跨国 IP 跳变（%s %s → %s %s）", "Cross-country IP jump (%s %s → %s %s)"), e.lastCountry, e.lastExitIP, cc, r.ExitIP))
		} else {
			add("ip_changed", fmt.Sprintf(L("出口 IP 已切换（%s → %s）", "Exit IP switched (%s → %s)"), e.lastExitIP, r.ExitIP))
		}
	}

	// 2. Domestic direct drop (CN / HK / MO) — highest AI ban risk
	if cc == "CN" || cc == "HK" || cc == "MO" {
		addCrit("restricted_region", fmt.Sprintf(L("出口落入受限地区 (%s)，访问 Claude/ChatGPT/Gemini 极易触发风控", "Exit is in a restricted region (%s); Claude/ChatGPT/Gemini may block or flag you"), cc))
	}

	// 3. Domestic DNS leak detection
	if leaks, ok := r.Leaks["dns"].(bool); ok && leaks {
		addCrit("dns_leak", L("检测到国内/跨区 DNS 泄露，解析请求绕过了代理", "DNS leak: lookups bypass the proxy to a domestic/foreign resolver"))
	}

	// 4. UDP / WebRTC real IP leak (common on airports without UDP relay)
	if rtcLeak, ok := r.Leaks["webrtc"].(bool); ok && rtcLeak {
		addCrit("udp_leak", L("检测到 UDP/STUN 泄露真实公网 IP（机场可能未开启 UDP 转发）", "UDP/STUN leaks your real public IP (the proxy may not relay UDP)"))
	}

	// 5. IPv6 leak detection (domestic broadband IPv6 bypassing IPv4 proxy)
	if cfg.CheckIPv6Leak && r.IPv6Leaking && r.IPv6LeakIP != "" {
		addCrit("ipv6_leak", fmt.Sprintf(L("检测到本地宽带 IPv6 偷跑（%s），可能绕过代理暴露真实位置", "Local IPv6 bypasses the proxy (%s) and may expose your location"), r.IPv6LeakIP))
	}

	// 6. Allowed regions whitelist check
	if len(cfg.AllowedRegions) > 0 && cc != "" {
		allowed := false
		for _, reg := range cfg.AllowedRegions {
			if strings.EqualFold(strings.TrimSpace(reg), cc) {
				allowed = true
				break
			}
		}
		if !allowed {
			addCrit("region_whitelist", fmt.Sprintf(L("出口地区 (%s) 不在你允许的安全地区白名单内", "Exit region (%s) is not in your allowed regions"), cc))
		}
	}

	// 7. Dirty airport / VPS IP (DNSBL blacklist or health score below sensitivity threshold)
	if r.DNSBL != nil {
		if listed, ok := r.DNSBL["listed_count"].(float64); ok && listed > 0 {
			addCrit("dnsbl", fmt.Sprintf(L("当前 IP 命中 %.0f 个公开黑名单（典型高风险脏 IP）", "IP is on %.0f public blacklists (high-risk IP)"), listed))
		}
	}
	minScore := cfg.MinHealthScore
	if minScore < 40 || minScore > 95 {
		minScore = 65
	}
	if r.HealthScore > 0 && r.HealthScore < minScore {
		addCrit("low_score", fmt.Sprintf(L("当前节点健康分过低 (%d/100，低于 %d 分警戒线)", "Health score too low (%d/100, below your %d threshold)"), r.HealthScore, minScore))
	}

	// 8. AI split-routing consistency check (Claude / ChatGPT / Grok exit IPs)
	if cfg.CheckAISplit && r.Platforms != nil {
		seenAI := map[string]bool{}
		for _, key := range []string{"claude", "chatgpt", "grok"} {
			if pm, ok := r.Platforms[key].(map[string]any); ok {
				ip := strings.TrimSpace(fmt.Sprint(pm["exit_ip"]))
				if ip != "" && ip != "<nil>" {
					seenAI[ip] = true
				}
			}
		}
		if len(seenAI) > 1 {
			add("ai_split", fmt.Sprintf(L("检测到 Claude / ChatGPT / Grok 走了 %d 个不同出口 IP，请检查分流规则", "Claude / ChatGPT / Grok use %d different exit IPs; check your routing rules"), len(seenAI)))
		}
	}

	// 9. Optional local NIC DNS hygiene check
	if cfg.CheckLocalDNS && r.Hygiene.DomesticDNS && r.Hygiene.DNSNote != "" {
		add("local_dns", fmt.Sprintf(L("本机网卡存在国内/本地 DNS (%s)，部分应用可能绕过代理泄露", "Network adapter uses a domestic/local DNS (%s); some apps may bypass the proxy"), r.Hygiene.DNSNote))
	}

	// 10. Optional terminal / CLI bypass check
	if cfg.CheckEnvProxy && r.Hygiene.EnvProxyMissing {
		add("env_proxy", L("当前仅开系统代理且未配置终端环境变量，终端 / IDE 可能直连泄露", "Only the system proxy is set; terminals / IDEs without proxy env vars may connect directly"))
	}

	// 11. Optional timezone consistency check
	if cfg.CheckTimezone && r.Hygiene.TimezoneMismatch && r.Hygiene.ExitTZ != "" {
		add("timezone", fmt.Sprintf(L("系统时区 (%s) 与出口时区 (%s) 不一致", "System timezone (%s) differs from exit timezone (%s)"), r.Hygiene.SystemTZ, r.Hygiene.ExitTZ))
	}

	// 12. Transparent proxy header leak check
	if cfg.CheckProxyHdr && r.IPProfile != nil {
		if leaked, ok := r.IPProfile["proxy_header_leak"].(bool); ok && leaked {
			addCrit("proxy_header", L("检测到透明代理头泄露（Via / Forwarded），可能暴露真实 IP", "Proxy headers (Via / Forwarded) leak and may expose your real IP"))
		}
	}

	// 13. Optional strict native residential/ISP mode
	if cfg.StrictNativeIP && r.IPProfile != nil {
		ipType := strings.TrimSpace(fmt.Sprint(r.IPProfile["ip_type"]))
		isNative, hasNative := r.IPProfile["is_native"].(bool)
		if ipType == "datacenter" || ipType == "proxy" || (hasNative && !isNative) {
			add("strict_native", L("高纯净模式提醒：当前出口为机房或广播 IP，建议切换原生住宅/商宽节点", "Strict mode: exit is a datacenter or broadcast IP; prefer a native residential node"))
		}
	}

	st.Triggers = triggers
	if critical {
		st.Level = "critical"
		st.Headline = triggers[0]
	} else if len(triggers) > 0 {
		st.Level = "warn"
		st.Headline = triggers[0]
	} else if cfg.TrustedIP != "" {
		st.Level = "safe"
		st.Headline = L("主动防御正常 · 已锁定可信出口", "Active defense OK · trusted exit locked")
	} else {
		st.Level = "safe"
		st.Headline = L("主动防御守护中 · 当前环境安全", "Active defense on · environment safe")
	}

	// Lead with the most severe reason so a "高危" alert never shows a mere notice.
	st.Kinds = kinds
	if len(kinds) > 0 {
		st.Primary = kinds[0]
	}
	if critIdx > 0 {
		st.Headline = triggers[critIdx]
		st.Primary = kinds[critIdx]
	}

	// Calm/clear streak tracking drives both alert de-dup reset and auto-action back-off reset.
	if critical {
		e.calmSince = time.Time{}
	} else if e.calmSince.IsZero() {
		e.calmSince = now
	}
	if len(triggers) > 0 {
		e.clearSince = time.Time{}
	} else if e.clearSince.IsZero() {
		e.clearSince = now
	}
	if !e.calmSince.IsZero() && now.Sub(e.calmSince) >= alertResetAfterClear {
		e.autoActStreak = 0
	}
	if !e.clearSince.IsZero() && now.Sub(e.clearSince) >= alertResetAfterClear {
		e.lastAlertKey = ""
	}

	// Active Interventions, with exponential back-off: if killing connections / switching
	// nodes did not clear the critical state, retrying every cycle only breaks the network.
	needResync := false
	canAutoAct := e.lastAutoActAt.IsZero() || now.Sub(e.lastAutoActAt) >= autoActCooldown(e.autoActStreak-1)

	clashAPI := r.Proxy.ClashAPI
	clashSecret := r.Proxy.ClashSecret
	if clashAPI == "" {
		clashAPI = cfg.ClashAPI
		clashSecret = cfg.ClashSecret
	}
	if critical && canAutoAct && r.Proxy.ClashDetected && clashAPI != "" && (cfg.AutoKillSwitch || cfg.AutoSwitchNode) {
		ctrl := clash.New(clashAPI, clashSecret)
		acted := false
		if cfg.AutoKillSwitch {
			if err := ctrl.CloseAllConnections(); err == nil {
				st.ActionsTaken = append(st.ActionsTaken, L("已自动熔断 Clash 活跃连接", "Closed all Clash connections"))
				acted = true
			}
		}
		if cfg.AutoSwitchNode {
			if newNode, err := ctrl.SwitchToSafeNode(cfg.BackupNode); err == nil {
				st.ActionsTaken = append(st.ActionsTaken, L("已自动切换至备用节点: ", "Switched to backup node: ")+newNode)
				acted = true
				needResync = true
			}
		}
		if acted {
			e.lastAutoActAt = now
			e.autoActStreak++
			if e.autoActStreak > 1 {
				st.ActionsTaken = append(st.ActionsTaken, fmt.Sprintf(L("风险未解除，下次自动处置将在 %s 后", "Risk persists; next automatic action in %s"), fmtDuration(autoActCooldown(e.autoActStreak-1), en)))
			}
		}
	}

	// Alert only when the situation changes (different level or set of reasons), when an
	// intervention ran, or as a periodic reminder — not on every probe cycle.
	if len(triggers) > 0 {
		alertKey := st.Level + "|" + strings.Join(kinds, ",")
		fresh := alertKey != e.lastAlertKey || now.Sub(e.lastAlertAt) >= alertRepeatInterval || len(st.ActionsTaken) > 0
		if fresh {
			body := st.Headline
			if len(st.ActionsTaken) > 0 {
				body += " · " + strings.Join(st.ActionsTaken, L("，", ", "))
			}
			if cfg.NotifyOnRisk && e.notifier != nil {
				title := L("LumaIP 主动防御提醒", "LumaIP active defense")
				if critical {
					title = L("LumaIP 高危风控拦截", "LumaIP high-risk alert")
				}
				e.notifier(title, body)
			}
			e.recordLocked(st.Level, body, now)
			e.lastAlertKey = alertKey
			e.lastAlertAt = now
		}
	}

	if r.ExitIP != "" {
		e.lastExitIP = r.ExitIP
		e.lastCountry = cc
	}
	e.lastStatus = st
	return st, needResync
}

func fmtDuration(d time.Duration, en bool) string {
	if d >= time.Minute {
		if en {
			return fmt.Sprintf("%d min", int(d.Round(time.Minute)/time.Minute))
		}
		return fmt.Sprintf("%d 分钟", int(d.Round(time.Minute)/time.Minute))
	}
	if en {
		return fmt.Sprintf("%d s", int(d/time.Second))
	}
	return fmt.Sprintf("%d 秒", int(d/time.Second))
}
