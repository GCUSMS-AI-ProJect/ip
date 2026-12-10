package probes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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
	OK        bool   `json:"ok"`
	LatencyMs int64  `json:"latency_ms"`
	Attempts  int    `json:"attempts,omitempty"` // 2 = the first try failed and was retried
	Reason    string `json:"reason,omitempty"`   // why it failed: timeout | refused | reset | dns | tls | http_5xx | error
}

type AuditReport struct {
	OK             bool             `json:"ok"`
	Safe           bool             `json:"safe"`
	HealthScore    int              `json:"health_score"`
	Grade          string           `json:"grade"`
	ExitIP         string           `json:"exit_ip"`
	DomesticIP     string           `json:"domestic_ip"`
	IPv6LeakIP     string           `json:"ipv6_leak_ip"`
	IPv6Leaking    bool             `json:"ipv6_leaking"`
	Geo            map[string]any   `json:"geo"`
	Leaks          map[string]any   `json:"leaks"`
	Env            map[string]any   `json:"env"`
	Platforms      map[string]any   `json:"platforms"`
	DNSBL          map[string]any   `json:"dnsbl"`
	IPProfile      map[string]any   `json:"ip_profile"`
	ScoreBreakdown []map[string]any `json:"score_breakdown"`
	Risks          []map[string]any `json:"risks"`
	Proxy          proxy.Status     `json:"proxy"`
	Hygiene        hygiene.EnvAudit `json:"hygiene"`
	SyncedAt       string           `json:"synced_at"`
	DurationMs     int64            `json:"duration_ms"`
	Error          string           `json:"error,omitempty"`
	AuthRequired   bool             `json:"auth_required,omitempty"`
	Mode           string           `json:"mode"`             // ModeCloud | ModeLocal
	Notice         string           `json:"notice,omitempty"` // why the report is local-only
}

func fetchTraceIP(client *http.Client, url string) string {
	ip, _ := fetchTrace(client, url)
	return ip
}

// fetchTrace reads Cloudflare's /cdn-cgi/trace: the exit IP and its country ("loc").
func fetchTrace(client *http.Client, url string) (ip, loc string) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", ""
	}
	req.Header.Set("User-Agent", "LumaIP/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", ""
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return parseTrace(string(body))
}

func parseTrace(body string) (ip, loc string) {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ip=") {
			ip = strings.TrimPrefix(line, "ip=")
		} else if strings.HasPrefix(line, "loc=") {
			loc = strings.TrimPrefix(line, "loc=")
		}
	}
	return ip, loc
}

// probeReachable checks that a site answers through the current route: a HEAD for its favicon,
// any HTTP status below 500 counts. A fast failure (dropped or refused connection) is weak
// evidence, so it is retried once on a fresh connection. A timeout is not retried: waiting the
// full budget (aiProbeTimeout) with no answer is already strong evidence.
func probeReachable(client *http.Client, url string) EndpointProbe {
	_, p := retryProbe(func() (string, EndpointProbe) { return "", probeOnce(client, url) })
	return p
}

// probeTrace is probeReachable for a Cloudflare-fronted site: a GET of /cdn-cgi/trace, which also
// returns the exit IP that site sees.
func probeTrace(client *http.Client, url string) (string, EndpointProbe) {
	return retryProbe(func() (string, EndpointProbe) { return traceOnce(client, url) })
}

// retryProbe applies the retry rule shared by the reachability probes.
func retryProbe(once func() (string, EndpointProbe)) (string, EndpointProbe) {
	ip, p := once()
	if p.OK || p.Reason == "timeout" {
		p.Attempts = 1
		return ip, p
	}
	time.Sleep(400 * time.Millisecond)
	ip, p = once()
	p.Attempts = 2
	return ip, p
}

func traceOnce(client *http.Client, url string) (string, EndpointProbe) {
	t0 := time.Now()
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", EndpointProbe{Reason: "error"}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 LumaIP/1.0")
	resp, err := client.Do(req)
	ms := time.Since(t0).Milliseconds()
	if err != nil {
		return "", EndpointProbe{LatencyMs: ms, Reason: failReason(err)}
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		return "", EndpointProbe{LatencyMs: ms, Reason: "http_5xx"}
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	ip, _ := parseTrace(string(body))
	return ip, EndpointProbe{OK: true, LatencyMs: ms}
}

// aiProbeTimeout is how long one AI reachability request may take before it counts as a timeout.
const aiProbeTimeout = 8 * time.Second

func probeOnce(client *http.Client, url string) EndpointProbe {
	t0 := time.Now()
	req, err := http.NewRequest("HEAD", url, nil)
	if err != nil {
		return EndpointProbe{Reason: "error"}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 LumaIP/1.0")
	resp, err := client.Do(req)
	ms := time.Since(t0).Milliseconds()
	if err != nil {
		return EndpointProbe{LatencyMs: ms, Reason: failReason(err)}
	}
	resp.Body.Close()
	if resp.StatusCode >= 500 {
		return EndpointProbe{LatencyMs: ms, Reason: "http_5xx"}
	}
	return EndpointProbe{OK: true, LatencyMs: ms}
}

// failReason buckets a transport error so the UI can say why a site was unreachable.
func failReason(err error) string {
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "timeout"
	}
	s := strings.ToLower(err.Error())
	switch {
	case strings.Contains(s, "no such host"), strings.Contains(s, "lookup "):
		return "dns"
	case strings.Contains(s, "refused"):
		return "refused"
	case strings.Contains(s, "reset"), strings.Contains(s, "eof"), strings.Contains(s, "broken pipe"):
		return "reset"
	case strings.Contains(s, "tls"), strings.Contains(s, "certificate"):
		return "tls"
	}
	return "error"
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

// Report modes: "cloud" = full verdict from the LumaIP backend; "local" = only what this machine
// can measure on its own (exit IP + country, AI reachability, UDP/IPv6 leaks), used when the user
// is not signed in or the backend is unreachable, so the app never shows an empty "failed" screen.
const (
	ModeCloud = "cloud"
	ModeLocal = "local"
)

// msg picks the zh/en variant for user-facing text produced on the Go side.
func msg(lang, zh, en string) string {
	if lang == "zh" || lang == "zh-TW" {
		return zh
	}
	return en
}

// RunFullAudit executes all local native probes concurrently and posts to LumaIP /v1/client/audit.
// ProbeFunc receives each AI reachability result as soon as it is measured, so the UI can show
// the fastest sites first instead of waiting for the whole audit. It may be nil.
type ProbeFunc func(name string, p EndpointProbe)

func RunFullAudit(backendURL, authToken, lang string, pStatus proxy.Status, onProbe ProbeFunc) AuditReport {
	emit := func(name string, p EndpointProbe) EndpointProbe {
		if onProbe != nil {
			onProbe(name, p)
		}
		return p
	}
	t0 := time.Now()
	client := proxy.BuildHTTPClient(pStatus, 4500*time.Millisecond)
	// AI reachability gets a longer budget: through a busy node a single HEAD can take 5-8s,
	// and calling that "unreachable" made the result flip between checks.
	aiClient := proxy.BuildHTTPClient(pStatus, aiProbeTimeout)

	var (
		cfIP, cfLoc, claudeIP, gptIP, grokIP, orIP, domIP string
		pClaude, pGpt, pGemini, pGrok, pOr                EndpointProbe
		dnsIP1, dnsIP2                                    string
		stunIP1, stunIP2                                  string
		ipv6IP                                            string
		ipv6Leaking                                       bool
		wg                                                sync.WaitGroup
	)

	// Claude, ChatGPT, Grok and OpenRouter sit behind Cloudflare: one /cdn-cgi/trace request per
	// site gives both the exit IP that site sees and its reachability. (Separate requests for
	// each doubled the connections and queued up behind a busy TUN.) Gemini uses its favicon.
	siteProbe := func(name, url string) (string, EndpointProbe) {
		ip, p := probeTrace(aiClient, url)
		emit(name, p)
		return ip, p
	}

	wg.Add(12)
	go func() { defer wg.Done(); cfIP, cfLoc = fetchTrace(client, "https://www.cloudflare.com/cdn-cgi/trace") }()
	go func() { defer wg.Done(); claudeIP, pClaude = siteProbe("claude", "https://claude.ai/cdn-cgi/trace") }()
	go func() { defer wg.Done(); gptIP, pGpt = siteProbe("chatgpt", "https://chatgpt.com/cdn-cgi/trace") }()
	go func() { defer wg.Done(); grokIP, pGrok = siteProbe("grok", "https://grok.com/cdn-cgi/trace") }()
	go func() { defer wg.Done(); orIP, pOr = siteProbe("openrouter", "https://openrouter.ai/cdn-cgi/trace") }()
	go func() { defer wg.Done(); domIP = fetchDomesticIP() }()
	go func() {
		defer wg.Done()
		pGemini = emit("gemini", probeReachable(aiClient, "https://gemini.google.com/favicon.ico"))
	}()
	go func() { defer wg.Done(); dnsIP1 = fetchEdnsIP(client) }()
	go func() { defer wg.Done(); dnsIP2 = fetchEdnsIP(client) }()
	go func() {
		defer wg.Done()
		stunIP1 = QuerySTUNPublicIP("stun.cloudflare.com:3478", 1800*time.Millisecond)
	}()
	go func() { defer wg.Done(); stunIP2 = QuerySTUNPublicIP("stun.l.google.com:19302", 1800*time.Millisecond) }()
	go func() { defer wg.Done(); ipv6IP, ipv6Leaking = probeDirectIPv6() }()
	wg.Wait()

	rtcIPs := dedup(stunIP1, stunIP2)
	dnsIPs := dedup(dnsIP1, dnsIP2)
	tzName, _ := time.Now().Zone()
	if loc := time.Local.String(); loc != "" && loc != "Local" {
		tzName = loc
	}
	browserLang := map[string]string{"zh": "zh-CN", "zh-TW": "zh-TW", "en": "en-US", "ja": "ja-JP", "ko": "ko-KR"}[lang]
	if browserLang == "" {
		browserLang = "zh-CN"
	}

	local := localInputs{
		exitIP: cfIP, country: cfLoc, domIP: domIP, rtcIPs: rtcIPs,
		ipv6IP: ipv6IP, ipv6Leaking: ipv6Leaking,
		probes: map[string]EndpointProbe{"claude": pClaude, "chatgpt": pGpt, "gemini": pGemini, "grok": pGrok, "openrouter": pOr},
		exits:  map[string]string{"claude": claudeIP, "chatgpt": gptIP, "grok": grokIP, "openrouter": orIP},
	}
	finishLocal := func(notice string, authRequired bool) AuditReport {
		r := buildLocalReport(local, pStatus, notice, authRequired, lang)
		r.DurationMs = time.Since(t0).Milliseconds()
		return r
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
		"browser_language":   browserLang,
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
			return finishLocal(msg(lang,
				"登录后可查看 IP 纯净度评分、DNS 泄露与黑名单检测",
				"Sign in to see the IP purity score, DNS leak and blacklist checks"), true)
		}
		if resp != nil {
			resp.Body.Close()
			resp = nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil || resp == nil {
		return finishLocal(msg(lang,
			"云端研判暂不可达，当前仅显示本地检测结果",
			"Cloud analysis is unreachable; showing local checks only"), false)
	}
	defer resp.Body.Close()

	var report AuditReport
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		return finishLocal(msg(lang,
			"云端返回异常，当前仅显示本地检测结果",
			"Cloud returned an invalid response; showing local checks only"), false)
	}

	report.Mode = ModeCloud
	mergeProbeDetails(report.Platforms, local.probes)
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

type localInputs struct {
	exitIP, country, domIP string
	rtcIPs                 []string
	ipv6IP                 string
	ipv6Leaking            bool
	probes                 map[string]EndpointProbe
	exits                  map[string]string
}

// buildLocalReport turns the locally measured data into a report the UI and the guard can use.
// Checks that need the backend (purity score, DNS geo, DNSBL, IP type) are simply absent.
func buildLocalReport(in localInputs, pStatus proxy.Status, notice string, authRequired bool, lang string) AuditReport {
	now := time.Now().Format("15:04:05")
	if in.exitIP == "" {
		// Not even the exit IP could be measured: the network itself is down.
		return AuditReport{
			OK:           false,
			Mode:         ModeLocal,
			AuthRequired: authRequired,
			Error:        msg(lang, "网络不可用，正在等待恢复", "Network unavailable, waiting to recover"),
			Proxy:        pStatus,
			SyncedAt:     now,
		}
	}

	platforms := map[string]any{}
	for name, p := range in.probes {
		entry := map[string]any{"reachable": p.OK}
		if p.OK {
			entry["latency_ms"] = p.LatencyMs
		}
		annotateProbe(entry, p)
		if ip := in.exits[name]; ip != "" {
			entry["exit_ip"] = ip
		}
		platforms[name] = entry
	}

	// UDP/STUN leak: a STUN-reported public IP that differs from the HTTP exit IP.
	var leakedRTC []string
	for _, ip := range in.rtcIPs {
		if ip != in.exitIP {
			leakedRTC = append(leakedRTC, ip)
		}
	}

	cc := strings.ToUpper(strings.TrimSpace(in.country))
	if cc == "XX" || cc == "T1" {
		cc = ""
	}
	r := AuditReport{
		OK:           true,
		Mode:         ModeLocal,
		AuthRequired: authRequired,
		Notice:       notice,
		ExitIP:       in.exitIP,
		DomesticIP:   in.domIP,
		IPv6LeakIP:   in.ipv6IP,
		IPv6Leaking:  in.ipv6Leaking && in.ipv6IP != "" && in.ipv6IP != in.exitIP,
		Geo:          map[string]any{"country_code": cc},
		Leaks:        map[string]any{"webrtc": len(leakedRTC) > 0, "webrtc_leaked_ips": leakedRTC},
		Platforms:    platforms,
		Proxy:        pStatus,
		Hygiene:      hygiene.Inspect(pStatus, ""),
		SyncedAt:     now,
	}
	return r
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

// annotateProbe adds how the reachability verdict was reached, so the UI can explain it.
func annotateProbe(entry map[string]any, p EndpointProbe) {
	if p.Attempts > 0 {
		entry["attempts"] = p.Attempts
	}
	if !p.OK && p.Reason != "" {
		entry["reason"] = p.Reason
	}
}

// mergeProbeDetails copies the local probe details (retries, failure reason) into the
// cloud report's platform entries; the backend only echoes reachable/latency.
func mergeProbeDetails(platforms map[string]any, probes map[string]EndpointProbe) {
	for name, p := range probes {
		if entry, ok := platforms[name].(map[string]any); ok {
			annotateProbe(entry, p)
		}
	}
}
