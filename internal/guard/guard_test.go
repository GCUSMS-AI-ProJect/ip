package guard

import (
	"strings"
	"testing"
	"time"

	"prism-mini/internal/config"
	"prism-mini/internal/probes"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestEngine() (*Engine, *fakeClock, *[]string) {
	clk := &fakeClock{t: time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)}
	var sent []string
	e := NewEngine()
	e.now = clk.now
	e.notifier = func(title, msg string) { sent = append(sent, title+" | "+msg) }
	return e, clk, &sent
}

func report(ip, cc string) probes.AuditReport {
	return probes.AuditReport{OK: true, ExitIP: ip, HealthScore: 90, Geo: map[string]any{"country_code": cc}}
}

func lockedCfg(ip, cc string) config.Settings {
	cfg := config.DefaultSettings()
	cfg.NotifyOnRisk = true
	cfg.TrustedIP = ip
	cfg.TrustedCountry = cc
	return cfg
}

func TestLockDriftSameCountryIsWarnNotCritical(t *testing.T) {
	e, _, sent := newTestEngine()
	st, _ := e.Evaluate(lockedCfg("1.1.1.1", "US"), report("2.2.2.2", "US"))
	if st.Level != "warn" {
		t.Fatalf("level = %q, want warn", st.Level)
	}
	if len(*sent) != 1 || strings.Contains((*sent)[0], "高危") {
		t.Fatalf("notifications = %v, want one non-critical notice", *sent)
	}
}

func TestLockDriftCrossCountryIsCritical(t *testing.T) {
	e, _, sent := newTestEngine()
	st, _ := e.Evaluate(lockedCfg("1.1.1.1", "BR"), report("2.2.2.2", "US"))
	if st.Level != "critical" {
		t.Fatalf("level = %q, want critical", st.Level)
	}
	if len(*sent) != 1 || !strings.Contains((*sent)[0], "高危") {
		t.Fatalf("notifications = %v, want one critical alert", *sent)
	}
}

func TestLockCountryLearnedForLegacyConfig(t *testing.T) {
	e, clk, _ := newTestEngine()
	cfg := lockedCfg("1.1.1.1", "") // locked before trusted_country existed
	e.Evaluate(cfg, report("1.1.1.1", "BR"))
	clk.advance(30 * time.Second)
	st, _ := e.Evaluate(cfg, report("2.2.2.2", "US"))
	if st.Level != "critical" {
		t.Fatalf("level = %q, want critical after learning lock country", st.Level)
	}
}

func TestPersistentDriftNotifiesOnceThenReminds(t *testing.T) {
	e, clk, sent := newTestEngine()
	cfg := lockedCfg("1.1.1.1", "US")
	ips := []string{"2.2.2.2", "3.3.3.3", "4.4.4.4"} // airport rotating exit IPs
	for i := 0; i < 20; i++ {                        // 10 minutes of 30s probes
		e.Evaluate(cfg, report(ips[i%len(ips)], "US"))
		clk.advance(30 * time.Second)
	}
	if len(*sent) != 1 {
		t.Fatalf("got %d notifications in 10 min, want 1: %v", len(*sent), *sent)
	}
	clk.advance(alertRepeatInterval)
	e.Evaluate(cfg, report("2.2.2.2", "US"))
	if len(*sent) != 2 {
		t.Fatalf("want a reminder after %s, got %d notifications", alertRepeatInterval, len(*sent))
	}
	if n := len(e.GetHistory()); n != 2 {
		t.Fatalf("history entries = %d, want 2", n)
	}
}

func TestEscalationAndRecurrenceNotify(t *testing.T) {
	e, clk, sent := newTestEngine()
	cfg := lockedCfg("1.1.1.1", "US")
	e.Evaluate(cfg, report("2.2.2.2", "US")) // warn
	clk.advance(30 * time.Second)
	e.Evaluate(cfg, report("2.2.2.2", "JP")) // escalates to critical
	if len(*sent) != 2 {
		t.Fatalf("escalation should notify, got %v", *sent)
	}
	// Back to the locked IP for a while, then drift again: counts as a new event.
	for i := 0; i < 5; i++ {
		clk.advance(30 * time.Second)
		e.Evaluate(cfg, report("1.1.1.1", "US"))
	}
	clk.advance(30 * time.Second)
	e.Evaluate(cfg, report("2.2.2.2", "JP"))
	if len(*sent) != 3 {
		t.Fatalf("recurrence after quiet period should notify, got %d", len(*sent))
	}
}

func TestCriticalHeadlinePreferredOverNotice(t *testing.T) {
	e, _, sent := newTestEngine()
	r := report("2.2.2.2", "US")
	r.Leaks = map[string]any{"dns": true}
	st, _ := e.Evaluate(lockedCfg("1.1.1.1", "US"), r)
	if st.Level != "critical" || !strings.Contains(st.Headline, "DNS") {
		t.Fatalf("level=%q headline=%q, want critical DNS headline", st.Level, st.Headline)
	}
	if st.Primary != "dns_leak" || len(st.Kinds) != 2 || st.Kinds[0] != "ip_lock" {
		t.Fatalf("primary=%q kinds=%v, want dns_leak primary with [ip_lock dns_leak]", st.Primary, st.Kinds)
	}
	if !strings.Contains((*sent)[0], "DNS") {
		t.Fatalf("critical alert body should lead with DNS leak: %v", *sent)
	}
}

func TestAutoActCooldownBackoff(t *testing.T) {
	cases := map[int]time.Duration{0: 45 * time.Second, 1: 90 * time.Second, 3: 6 * time.Minute, 10: autoActMaxCooldown}
	for streak, want := range cases {
		if got := autoActCooldown(streak); got != want {
			t.Errorf("autoActCooldown(%d) = %s, want %s", streak, got, want)
		}
	}
}

func TestEnglishMessages(t *testing.T) {
	e, _, sent := newTestEngine()
	cfg := lockedCfg("1.1.1.1", "BR")
	cfg.Language = "en"
	st, _ := e.Evaluate(cfg, report("2.2.2.2", "US"))
	if !strings.Contains(st.Headline, "another country") {
		t.Fatalf("headline = %q, want English text", st.Headline)
	}
	if len(*sent) != 1 || !strings.HasPrefix((*sent)[0], "LumaIP high-risk alert") {
		t.Fatalf("notification = %v, want English title", *sent)
	}
}
