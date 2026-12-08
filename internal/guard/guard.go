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
	Level        string   `json:"level"`         // "safe" | "warn" | "critical"
	Headline     string   `json:"headline"`      // Short status line
	TrustedIP    string   `json:"trusted_ip"`    // Locked IP if any
	IPDrifted    bool     `json:"ip_drifted"`    // True if exit IP changed or violated trusted lock
	PreviousIP   string   `json:"previous_ip"`
	Triggers     []string `json:"triggers"`      // Precise reasons (CN drop, DNS leak, UDP leak, dirty IP, drift)
	ActionsTaken []string `json:"actions_taken"` // Active interventions executed (kill-switch, auto-switch, toast)
	ClashReady   bool     `json:"clash_ready"`
	UpdatedAt    string   `json:"updated_at"`
}

type Event struct {
	Time    string `json:"time"`
	Level   string `json:"level"`   // "info" | "warn" | "critical"
	Summary string `json:"summary"`
}

type Engine struct {
	mu             sync.Mutex
	lastExitIP     string
	lastCountry    string
	lastNotifyAt   time.Time
	lastNotifyKey  string
	lastAutoActAt  time.Time
	lastStatus     Status
	history        []Event
	lastEventKey   string
	lastEventAt    time.Time
}

func NewEngine() *Engine {
	return &Engine{
		lastStatus: Status{Level: "safe", Headline: "主动防御待命"},
		history:    make([]Event, 0, 20),
	}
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
	e.recordLocked(level, summary, time.Now())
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

	st := Status{
		Level:      "safe",
		TrustedIP:  cfg.TrustedIP,
		PreviousIP: e.lastExitIP,
		ClashReady: r.Proxy.ClashDetected,
		UpdatedAt:  time.Now().Format("15:04:05"),
	}

	if !r.OK {
		st.Level = "warn"
		st.Headline = "网络探测异常，暂无法验证安全性"
		e.lastStatus = st
		return st, false
	}

	cc := strings.ToUpper(fmt.Sprint(r.Geo["country_code"]))
	if cc == "<NIL>" {
		cc = ""
	}

	var triggers []string
	critical := false

	// 1. Check trusted IP lock or unexpected IP drift
	if cfg.TrustedIP != "" && r.ExitIP != "" && r.ExitIP != cfg.TrustedIP {
		st.IPDrifted = true
		critical = true
		triggers = append(triggers, fmt.Sprintf("出口 IP 偏离锁定地址（%s → %s）", cfg.TrustedIP, r.ExitIP))
	} else if e.lastExitIP != "" && r.ExitIP != "" && r.ExitIP != e.lastExitIP {
		st.IPDrifted = true
		if e.lastCountry != "" && cc != "" && cc != e.lastCountry {
			critical = true
			triggers = append(triggers, fmt.Sprintf("检测到跨国 IP 跳变（%s %s → %s %s）", e.lastCountry, e.lastExitIP, cc, r.ExitIP))
		} else {
			triggers = append(triggers, fmt.Sprintf("出口 IP 已切换（%s → %s）", e.lastExitIP, r.ExitIP))
		}
	}

	// 2. Domestic direct drop (CN / HK / MO) — highest AI ban risk
	if cc == "CN" || cc == "HK" || cc == "MO" {
		critical = true
		triggers = append(triggers, fmt.Sprintf("出口落入受限地区 (%s)，访问 Claude/ChatGPT/Gemini 极易触发风控", cc))
	}

	// 3. Domestic DNS leak detection
	if leaks, ok := r.Leaks["dns"].(bool); ok && leaks {
		critical = true
		triggers = append(triggers, "检测到国内/跨区 DNS 泄露，解析请求绕过了代理")
	}

	// 4. UDP / WebRTC real IP leak (common on airports without UDP relay)
	if rtcLeak, ok := r.Leaks["webrtc"].(bool); ok && rtcLeak {
		critical = true
		triggers = append(triggers, "检测到 UDP/STUN 泄露真实公网 IP（机场可能未开启 UDP 转发）")
	}

	// 5. IPv6 leak detection (domestic broadband IPv6 bypassing IPv4 proxy)
	if cfg.CheckIPv6Leak && r.IPv6Leaking && r.IPv6LeakIP != "" {
		critical = true
		triggers = append(triggers, fmt.Sprintf("检测到本地宽带 IPv6 偷跑（%s），可能绕过代理暴露真实位置", r.IPv6LeakIP))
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
			critical = true
			triggers = append(triggers, fmt.Sprintf("出口地区 (%s) 不在你允许的安全地区白名单内", cc))
		}
	}

	// 7. Dirty airport / VPS IP (DNSBL blacklist or health score below sensitivity threshold)
	if r.DNSBL != nil {
		if listed, ok := r.DNSBL["listed_count"].(float64); ok && listed > 0 {
			critical = true
			triggers = append(triggers, fmt.Sprintf("当前 IP 命中 %.0f 个公开黑名单（典型高风险脏 IP）", listed))
		}
	}
	minScore := cfg.MinHealthScore
	if minScore < 40 || minScore > 95 {
		minScore = 65
	}
	if r.HealthScore > 0 && r.HealthScore < minScore {
		critical = true
		triggers = append(triggers, fmt.Sprintf("当前节点健康分过低 (%d/100，低于 %d 分警戒线)", r.HealthScore, minScore))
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
			triggers = append(triggers, fmt.Sprintf("检测到 Claude / ChatGPT / Grok 走了 %d 个不同出口 IP，请检查分流规则", len(seenAI)))
		}
	}

	// 9. Optional local NIC DNS hygiene check
	if cfg.CheckLocalDNS && r.Hygiene.DomesticDNS && r.Hygiene.DNSNote != "" {
		triggers = append(triggers, fmt.Sprintf("本机网卡存在国内/本地 DNS (%s)，部分应用可能绕过代理泄露", r.Hygiene.DNSNote))
	}

	// 10. Optional terminal / CLI bypass check
	if cfg.CheckEnvProxy && r.Hygiene.EnvProxyMissing {
		triggers = append(triggers, "当前仅开系统代理且未配置终端环境变量，终端 / IDE 可能直连泄露")
	}

	// 11. Optional timezone consistency check
	if cfg.CheckTimezone && r.Hygiene.TimezoneMismatch && r.Hygiene.ExitTZ != "" {
		triggers = append(triggers, fmt.Sprintf("系统时区 (%s) 与出口时区 (%s) 不一致", r.Hygiene.SystemTZ, r.Hygiene.ExitTZ))
	}

	// 12. Transparent proxy header leak check
	if cfg.CheckProxyHdr && r.IPProfile != nil {
		if leaked, ok := r.IPProfile["proxy_header_leak"].(bool); ok && leaked {
			critical = true
			triggers = append(triggers, "检测到透明代理头泄露（Via / Forwarded），可能暴露真实 IP")
		}
	}

	// 13. Optional strict native residential/ISP mode
	if cfg.StrictNativeIP && r.IPProfile != nil {
		ipType := strings.TrimSpace(fmt.Sprint(r.IPProfile["ip_type"]))
		isNative, hasNative := r.IPProfile["is_native"].(bool)
		if ipType == "datacenter" || ipType == "proxy" || (hasNative && !isNative) {
			triggers = append(triggers, "高纯净模式提醒：当前出口为机房或广播 IP，建议切换原生住宅/商宽节点")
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
		st.Headline = "主动防御正常 · 已锁定可信出口"
	} else {
		st.Level = "safe"
		st.Headline = "主动防御守护中 · 当前环境安全"
	}

	// Active Interventions (cooldown-protected to avoid loops)
	needResync := false
	now := time.Now()
	canAutoAct := now.Sub(e.lastAutoActAt) >= 45*time.Second

	clashAPI := r.Proxy.ClashAPI
	clashSecret := r.Proxy.ClashSecret
	if clashAPI == "" {
		clashAPI = cfg.ClashAPI
		clashSecret = cfg.ClashSecret
	}
	if critical && canAutoAct && r.Proxy.ClashDetected && clashAPI != "" {
		ctrl := clash.New(clashAPI, clashSecret)
		if cfg.AutoKillSwitch {
			if err := ctrl.CloseAllConnections(); err == nil {
				st.ActionsTaken = append(st.ActionsTaken, "已自动熔断 Clash 活跃连接")
				e.lastAutoActAt = now
			}
		}
		if cfg.AutoSwitchNode {
			if newNode, err := ctrl.SwitchToSafeNode(cfg.BackupNode); err == nil {
				st.ActionsTaken = append(st.ActionsTaken, "已自动切换至备用节点: "+newNode)
				e.lastAutoActAt = now
				needResync = true
			}
		}
	}

	// Native OS Notification (deduplicated with 45s cooldown for identical alerts)
	if cfg.NotifyOnRisk && len(triggers) > 0 {
		key := st.Level + "|" + triggers[0]
		if key != e.lastNotifyKey || now.Sub(e.lastNotifyAt) >= 45*time.Second {
			title := "LumaIP 主动防御提醒"
			if critical {
				title = "LumaIP 高危风控拦截"
			}
			body := triggers[0]
			if len(st.ActionsTaken) > 0 {
				body += " · " + strings.Join(st.ActionsTaken, "，")
			}
			notify.Send(title, body)
			e.lastNotifyKey = key
			e.lastNotifyAt = now
		}
	}

	if len(triggers) > 0 {
		summary := triggers[0]
		if len(st.ActionsTaken) > 0 {
			summary += " · " + strings.Join(st.ActionsTaken, "，")
		}
		e.recordLocked(st.Level, summary, now)
	}

	if r.ExitIP != "" {
		e.lastExitIP = r.ExitIP
		e.lastCountry = cc
	}
	e.lastStatus = st
	return st, needResync
}
