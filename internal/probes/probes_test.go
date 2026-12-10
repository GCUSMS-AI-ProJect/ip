package probes

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"prism-mini/internal/proxy"
)

func TestParseTrace(t *testing.T) {
	body := "fl=123\nh=www.cloudflare.com\nip=104.224.135.64\nts=1.2\nloc=US\ntls=TLSv1.3\n"
	ip, loc := parseTrace(body)
	if ip != "104.224.135.64" || loc != "US" {
		t.Fatalf("parseTrace = (%q, %q)", ip, loc)
	}
	if ip, loc := parseTrace("ip=1.1.1.1\r\nloc=JP\r\n"); ip != "1.1.1.1" || loc != "JP" {
		t.Fatalf("CRLF body: (%q, %q)", ip, loc)
	}
}

func localIn() localInputs {
	return localInputs{
		exitIP:  "104.224.135.64",
		country: "us",
		rtcIPs:  []string{"104.224.135.64"},
		probes: map[string]EndpointProbe{
			"claude": {OK: true, LatencyMs: 180},
			"grok":   {OK: false, LatencyMs: 4500},
		},
		exits: map[string]string{"claude": "104.224.135.64"},
	}
}

func TestBuildLocalReport(t *testing.T) {
	r := buildLocalReport(localIn(), proxy.Status{Mode: "tun"}, "sign in", true, "zh")
	if !r.OK || r.Mode != ModeLocal || !r.AuthRequired || r.Notice != "sign in" {
		t.Fatalf("unexpected header fields: %+v", r)
	}
	if cc, _ := r.Geo["country_code"].(string); cc != "US" {
		t.Fatalf("country_code = %q, want US", cc)
	}
	if r.HealthScore != 0 || r.DNSBL != nil || r.IPProfile != nil {
		t.Fatalf("cloud-only fields must stay empty in local mode")
	}
	claude := r.Platforms["claude"].(map[string]any)
	if claude["reachable"] != true || claude["latency_ms"] != int64(180) || claude["exit_ip"] != "104.224.135.64" {
		t.Fatalf("claude = %v", claude)
	}
	grok := r.Platforms["grok"].(map[string]any)
	if grok["reachable"] != false {
		t.Fatalf("grok = %v", grok)
	}
	if _, has := grok["latency_ms"]; has {
		t.Fatalf("unreachable probe must not report a latency: %v", grok)
	}
	if r.Leaks["webrtc"] != false {
		t.Fatalf("same STUN and exit IP must not count as a UDP leak")
	}
}

func TestBuildLocalReportUDPLeak(t *testing.T) {
	in := localIn()
	in.rtcIPs = []string{"104.224.135.64", "36.112.1.2"}
	r := buildLocalReport(in, proxy.Status{}, "", false, "en")
	leaked, _ := r.Leaks["webrtc_leaked_ips"].([]string)
	if r.Leaks["webrtc"] != true || len(leaked) != 1 || leaked[0] != "36.112.1.2" {
		t.Fatalf("leaks = %v", r.Leaks)
	}
}

func TestBuildLocalReportNoNetwork(t *testing.T) {
	in := localIn()
	in.exitIP = ""
	r := buildLocalReport(in, proxy.Status{}, "", false, "en")
	if r.OK || r.Error != "Network unavailable, waiting to recover" {
		t.Fatalf("want a failed report with an English error, got ok=%v err=%q", r.OK, r.Error)
	}
}

func TestProbeReachableRetriesOnce(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			// Drop the first connection like a flaky proxy node would.
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			conn.Close()
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p := probeReachable(&http.Client{Timeout: 2 * time.Second}, srv.URL+"/favicon.ico")
	if !p.OK || p.Attempts != 2 {
		t.Fatalf("want reachable after one retry, got %+v", p)
	}

	srv.Close()
	p = probeReachable(&http.Client{Timeout: 2 * time.Second}, srv.URL+"/favicon.ico")
	if p.OK || p.Attempts != 2 || p.Reason == "" {
		t.Fatalf("want unreachable with a reason after two tries, got %+v", p)
	}
}
