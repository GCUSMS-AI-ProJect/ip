//go:build linux

package hygiene

import (
	"net"
	"os"
	"os/exec"
	"strings"
)

func getLocalDNSServers() []string {
	seen := map[string]bool{}
	var res []string
	add := func(raw string) {
		ipStr := strings.TrimSpace(raw)
		if idx := strings.IndexByte(ipStr, '%'); idx > 0 {
			ipStr = ipStr[:idx]
		}
		if ip := net.ParseIP(ipStr); ip != nil && !seen[ipStr] {
			seen[ipStr] = true
			res = append(res, ipStr)
		}
	}

	// 1. Query systemd-resolved on Ubuntu / modern Linux
	if out, err := exec.Command("resolvectl", "dns").Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			_, rhs, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			for _, tok := range strings.Fields(rhs) {
				add(tok)
			}
		}
	}

	// 2. Also inspect /etc/resolv.conf
	if data, err := os.ReadFile("/etc/resolv.conf"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "nameserver") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					add(fields[1])
				}
			}
		}
	}
	return res
}

// FlushDNSCache flushes systemd-resolved cache on Ubuntu/Linux silently.
func FlushDNSCache() error {
	if bin, err := exec.LookPath("resolvectl"); err == nil {
		_ = exec.Command(bin, "flush-caches").Run()
		return nil
	}
	if bin, err := exec.LookPath("systemd-resolve"); err == nil {
		_ = exec.Command(bin, "--flush-caches").Run()
	}
	return nil
}
