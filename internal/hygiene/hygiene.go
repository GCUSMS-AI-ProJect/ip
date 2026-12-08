package hygiene

import (
	"net"
	"os"
	"strings"
	"time"

	"prism-mini/internal/proxy"
)

type EnvAudit struct {
	LocalDNS         []string `json:"local_dns"`
	DomesticDNS      bool     `json:"domestic_dns"`
	DNSNote          string   `json:"dns_note,omitempty"`
	EnvProxyMissing  bool     `json:"env_proxy_missing"`
	EnvProxyHint     string   `json:"env_proxy_hint,omitempty"`
	SystemTZ         string   `json:"system_tz,omitempty"`
	ExitTZ           string   `json:"exit_tz,omitempty"`
	TimezoneMismatch bool     `json:"timezone_mismatch"`
}

var domesticPublicDNS = []string{
	"114.114.114.114", "114.114.115.115",
	"223.5.5.5", "223.6.6.6",
	"119.29.29.29", "182.254.116.116",
	"180.76.76.76", "1.2.4.8", "210.2.4.8",
	"101.226.4.6", "218.30.118.6",
}

func isDomesticOrLocalDNS(ipStr string) bool {
	ipStr = strings.TrimSpace(ipStr)
	for _, d := range domesticPublicDNS {
		if ipStr == d {
			return true
		}
	}
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	// Ignore Clash Fake-IP / TUN virtual DNS (198.18.0.0/15, 198.18.0.2, 127.0.0.1)
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 198 && (ip4[1] == 18 || ip4[1] == 19) {
			return false
		}
		if ip4[0] == 127 {
			return false
		}
		// Local router / ISP private DNS (192.168.x.x / 10.x.x.x)
		if ip4[0] == 192 && ip4[1] == 168 {
			return true
		}
	}
	return false
}

// Inspect audits local NIC DNS servers, terminal proxy env vars, and timezone alignment.
func Inspect(pStatus proxy.Status, exitTZ string) EnvAudit {
	var out EnvAudit

	// 1. Local NIC DNS inspection (only flag domestic/router DNS when TUN isn't taking over DNS)
	servers := getLocalDNSServers()
	out.LocalDNS = servers
	hasFakeIP := false
	var flagged []string
	for _, s := range servers {
		if strings.HasPrefix(s, "198.18.") || strings.HasPrefix(s, "198.19.") {
			hasFakeIP = true
		}
		if isDomesticOrLocalDNS(s) {
			flagged = append(flagged, s)
		}
	}
	if len(flagged) > 0 && !hasFakeIP && pStatus.TunInterface == "" {
		out.DomesticDNS = true
		out.DNSNote = strings.Join(flagged, ", ")
	}

	// 2. Terminal / CLI proxy env check (relevant when only System Proxy is active without TUN)
	if pStatus.Mode == "system_proxy" && pStatus.TunInterface == "" && pStatus.ProxyAddress != "" {
		hp := strings.TrimSpace(os.Getenv("HTTP_PROXY")) + strings.TrimSpace(os.Getenv("http_proxy"))
		hsp := strings.TrimSpace(os.Getenv("HTTPS_PROXY")) + strings.TrimSpace(os.Getenv("https_proxy"))
		ap := strings.TrimSpace(os.Getenv("ALL_PROXY")) + strings.TrimSpace(os.Getenv("all_proxy"))
		if hp == "" && hsp == "" && ap == "" {
			out.EnvProxyMissing = true
			addr := pStatus.ProxyAddress
			if !strings.Contains(addr, "://") {
				addr = "http://" + addr
			}
			out.EnvProxyHint = addr
		}
	}

	// 3. System timezone vs exit IP timezone comparison
	now := time.Now()
	_, sysOff := now.Zone()
	sysName := formatOffset(sysOff)
	out.SystemTZ = sysName
	out.ExitTZ = strings.TrimSpace(exitTZ)
	if out.ExitTZ != "" {
		if loc, err := time.LoadLocation(out.ExitTZ); err == nil {
			_, exitOff := now.In(loc).Zone()
			if sysOff != exitOff {
				out.TimezoneMismatch = true
			}
		} else if !strings.Contains(strings.ToLower(out.ExitTZ), "shanghai") && sysOff == 8*3600 {
			// Fallback if tzdata not embedded on minimal Windows
			out.TimezoneMismatch = true
		}
	}
	return out
}

func formatOffset(sec int) string {
	sign := "+"
	if sec < 0 {
		sign = "-"
		sec = -sec
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	if m == 0 {
		return "UTC" + sign + itoa(h)
	}
	return "UTC" + sign + itoa(h) + ":" + itoa(m)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
