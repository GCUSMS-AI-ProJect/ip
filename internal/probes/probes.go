package probes

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"prism-mini/internal/hygiene"
	"prism-mini/internal/proxy"
)

type EndpointProbe struct {
	OK        bool  `json:"ok"`
	LatencyMs int64 `json:"latency_ms"`
}

type AuditReport struct {
	OK          bool                   `json:"ok"`
	Safe        bool                   `json:"safe"`
	HealthScore int                    `json:"health_score"`
	Grade       string                 `json:"grade"`
	ExitIP      string                 `json:"exit_ip"`
	DomesticIP  string                 `json:"domestic_ip"`
	IPv6LeakIP  string                 `json:"ipv6_leak_ip"`
	IPv6Leaking bool                   `json:"ipv6_leaking"`
	Geo         map[string]any         `json:"geo"`
	Leaks       map[string]any         `json:"leaks"`
	Env         map[string]any         `json:"env"`
	Platforms   map[string]any         `json:"platforms"`
	DNSBL          map[string]any         `json:"dnsbl"`
	IPProfile      map[string]any         `json:"ip_profile"`
	ScoreBreakdown []map[string]any       `json:"score_breakdown"`
	Risks          []map[string]any       `json:"risks"`
	Proxy       proxy.Status           `json:"proxy"`
	Hygiene     hygiene.EnvAudit       `json:"hygiene"`
	SyncedAt     string                 `json:"synced_at"`
	DurationMs   int64                  `json:"duration_ms"`
	Error        string                 `json:"error,omitempty"`
	AuthRequired bool                   `json:"auth_required,omitempty"`
}

func fetchTraceIP(client *http.Client, url string) string {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "LumaIP/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	for _, line := range strings.Split(string(body), "\n") {
		if strings.HasPrefix(line, "ip=") {
			return strings.TrimSpace(strings.TrimPrefix(line, "ip="))
		}
	}
	return ""
}

func probeReachable(client *http.Client, url string) EndpointProbe {
	t0 := time.Now()
	req, err := http.NewRequest("HEAD", url, nil)
	if err != nil {
		return EndpointProbe{OK: false, LatencyMs: 0}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 LumaIP/1.0")
	resp, err := client.Do(req)
	ms := time.Since(t0).Milliseconds()
	if err != nil {
		return EndpointProbe{OK: false, LatencyMs: ms}
	}
	resp.Body.Close()
	return EndpointProbe{OK: resp.StatusCode > 0 && resp.StatusCode < 500, LatencyMs: ms}
}

func fetchEdnsIP(client *http.Client) string {
	req, err := http.NewRequest("GET", "https://edns.ip-api.com/json", nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "LumaIP/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var j struct {
		DNS struct {
			IP string `json:"ip"`
		} `json:"dns"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&j); err != nil {
		return ""
	}
	return strings.TrimSpace(j.DNS.IP)
}

func fetchDomesticIP() string {
	// Direct client (no proxy) to detect domestic exit if reachable
	c := &http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("https://myip.ipip.net/json")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var j struct {
		Data struct {
			IP string `json:"ip"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&j); err != nil {
		return ""
	}
	return strings.TrimSpace(j.Data.IP)
}

func localGlobalIPv6Prefixes() []string {
	var prefixes []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return prefixes
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP == nil || ipNet.IP.To4() != nil || !ipNet.IP.IsGlobalUnicast() {
				continue
			}
			// /64 prefix bytes (first 8 bytes)
			ip16 := ipNet.IP.To16()
			if len(ip16) == 16 {
				prefixes = append(prefixes, string(ip16[:8]))
			}
		}
	}
	return prefixes
}

// probeDirectIPv6 tests if direct public IPv6 traffic bypasses the proxy and exposes the local ISP IPv6.
func probeDirectIPv6() (string, bool) {
	dialer := &net.Dialer{Timeout: 1600 * time.Millisecond}
	c := &http.Client{
		Timeout: 2000 * time.Millisecond,
		Transport: &http.Transport{
			Proxy: nil,
			DialContext: func(ctx context.Context, _ string, addr string) (net.Conn, error) {
				return dialer.DialContext(ctx, "tcp6", addr)
			},
		},
	}

	endpoints := []string{"https://api6.ipify.org", "https://ipv6.icanhazip.com"}
	var pubV6 string
	for _, ep := range endpoints {
		req, err := http.NewRequest("GET", ep, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "LumaIP/1.0")
		resp, err := c.Do(req)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 128))
		resp.Body.Close()
		candidate := strings.TrimSpace(string(body))
		if ip := net.ParseIP(candidate); ip != nil && ip.To4() == nil && ip.IsGlobalUnicast() {
			pubV6 = candidate
			break
		}
	}
	if pubV6 == "" {
		return "", false
	}

	parsed := net.ParseIP(pubV6).To16()
	// Confirm leak: matches a local physical NIC /64 prefix, or is a known Chinese ISP IPv6 prefix
	for _, pref := range localGlobalIPv6Prefixes() {
		if len(parsed) == 16 && string(parsed[:8]) == pref {
			return pubV6, true
		}
	}
	low := strings.ToLower(pubV6)
	for _, cnPref := range []string{"2408:", "2409:", "240a:", "240c:", "240e:"} {
		if strings.HasPrefix(low, cnPref) {
			return pubV6, true
		}
	}
	return pubV6, false
}

// RunFullAudit executes all local native probes concurrently and posts to LumaIP /v1/client/audit.
func RunFullAudit(backendURL, authToken string, pStatus proxy.Status) AuditReport {
	t0 := time.Now()
	client := proxy.BuildHTTPClient(pStatus, 4500*time.Millisecond)

	var (
		cfIP, claudeIP, gptIP, grokIP, orIP, domIP string
		pClaude, pGpt, pGemini, pGrok, pOr         EndpointProbe
		dnsIP1, dnsIP2                             string
		stunIP1, stunIP2                           string
		ipv6IP                                     string
		ipv6Leaking                                bool
		wg                                         sync.WaitGroup
	)

	wg.Add(16)
	go func() { defer wg.Done(); cfIP = fetchTraceIP(client, "https://www.cloudflare.com/cdn-cgi/trace") }()
	go func() { defer wg.Done(); claudeIP = fetchTraceIP(client, "https://claude.ai/cdn-cgi/trace") }()
	go func() { defer wg.Done(); gptIP = fetchTraceIP(client, "https://chatgpt.com/cdn-cgi/trace") }()
	go func() { defer wg.Done(); grokIP = fetchTraceIP(client, "https://grok.com/cdn-cgi/trace") }()
	go func() { defer wg.Done(); orIP = fetchTraceIP(client, "https://openrouter.ai/cdn-cgi/trace") }()
	go func() { defer wg.Done(); domIP = fetchDomesticIP() }()
	go func() { defer wg.Done(); pClaude = probeReachable(client, "https://claude.ai/favicon.ico") }()
	go func() { defer wg.Done(); pGpt = probeReachable(client, "https://chatgpt.com/favicon.ico") }()
	go func() { defer wg.Done(); pGemini = probeReachable(client, "https://gemini.google.com/favicon.ico") }()
	go func() { defer wg.Done(); pGrok = probeReachable(client, "https://grok.com/favicon.ico") }()
	go func() { defer wg.Done(); pOr = probeReachable(client, "https://openrouter.ai/favicon.ico") }()
	go func() { defer wg.Done(); dnsIP1 = fetchEdnsIP(client) }()
	go func() { defer wg.Done(); dnsIP2 = fetchEdnsIP(client) }()
	go func() { defer wg.Done(); stunIP1 = QuerySTUNPublicIP("stun.cloudflare.com:3478", 1800*time.Millisecond) }()
	go func() { defer wg.Done(); stunIP2 = QuerySTUNPublicIP("stun.l.google.com:19302", 1800*time.Millisecond) }()
	go func() { defer wg.Done(); ipv6IP, ipv6Leaking = probeDirectIPv6() }()
	wg.Wait()

	rtcIPs := dedup(stunIP1, stunIP2)
	dnsIPs := dedup(dnsIP1, dnsIP2)
	tzName, _ := time.Now().Zone()
	if loc := time.Local.String(); loc != "" && loc != "Local" {
		tzName = loc
	}

	payload := map[string]any{
		"exit_ip":            cfIP,
		"claude_exit_ip":     firstNonEmpty(claudeIP, cfIP),
		"chatgpt_exit_ip":    firstNonEmpty(gptIP, cfIP),
		"grok_exit_ip":       firstNonEmpty(grokIP, cfIP),
		"openrouter_exit_ip": firstNonEmpty(orIP, cfIP),
		"webrtc_ips":         rtcIPs,
		"dns_resolver_ips":   dnsIPs,
		"browser_timezone":   tzName,
		"browser_language":   "zh-CN",
		"probes": map[string]any{
			"claude":     pClaude,
			"chatgpt":    pGpt,
			"gemini":     pGemini,
			"grok":       pGrok,
			"openrouter": pOr,
		},
		"include_dnsbl": true,
	}

	rawBody, _ := json.Marshal(payload)
	apiURL := strings.TrimRight(backendURL, "/") + "/v1/client/audit"

	var resp *http.Response
	var err error
	clients := []*http.Client{client, {Timeout: 5 * time.Second}}
	for attempt := 0; attempt < 2; attempt++ {
		c := clients[attempt]
		req, rerr := http.NewRequest("POST", apiURL, bytes.NewReader(rawBody))
		if rerr != nil {
			err = rerr
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "LumaIP/1.0")
		if strings.TrimSpace(authToken) != "" {
			req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(authToken))
		}
		resp, err = c.Do(req)
		if err == nil && resp.StatusCode == 200 {
			break
		}
		if err == nil && (resp.StatusCode == 401 || resp.StatusCode == 403) {
			resp.Body.Close()
			return AuditReport{
				OK:           false,
				AuthRequired: true,
				Error:        "请先使用邮箱登录或注册账号",
				Proxy:        pStatus,
				SyncedAt:     time.Now().Format("15:04:05"),
				DurationMs:   time.Since(t0).Milliseconds(),
			}
		}
		if resp != nil {
			resp.Body.Close()
			resp = nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil || resp == nil {
		msg := "云端研判服务暂不可达，请稍后重试"
		if err != nil {
			msg = "网络波动，正在等待恢复"
		}
		return AuditReport{
			OK:         false,
			Error:      msg,
			Proxy:      pStatus,
			SyncedAt:   time.Now().Format("15:04:05"),
			DurationMs: time.Since(t0).Milliseconds(),
		}
	}
	defer resp.Body.Close()

	var report AuditReport
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		return AuditReport{
			OK:         false,
			Error:      "云端节点短暂重连中，请点击刷新重试",
			Proxy:      pStatus,
			SyncedAt:   time.Now().Format("15:04:05"),
			DurationMs: time.Since(t0).Milliseconds(),
		}
	}

	report.DomesticIP = domIP
	report.IPv6LeakIP = ipv6IP
	report.IPv6Leaking = ipv6Leaking && ipv6IP != "" && ipv6IP != report.ExitIP
	report.Proxy = pStatus
	exitTZ, _ := report.Geo["timezone"].(string)
	report.Hygiene = hygiene.Inspect(pStatus, exitTZ)
	report.SyncedAt = time.Now().Format("15:04:05")
	report.DurationMs = time.Since(t0).Milliseconds()
	return report
}

func dedup(vals ...string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}
