//go:build !windows

package hygiene

import (
	"net"
	"os/exec"
	"strings"
)

func getLocalDNSServers() []string {
	out, err := exec.Command("scutil", "--dns").Output()
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var res []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "nameserver[") {
			continue
		}
		_, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		ipStr := strings.TrimSpace(val)
		if ip := net.ParseIP(ipStr); ip != nil && !seen[ipStr] {
			seen[ipStr] = true
			res = append(res, ipStr)
		}
	}
	return res
}

// FlushDNSCache clears the macOS DNS cache silently.
func FlushDNSCache() error {
	_ = exec.Command("dscacheutil", "-flushcache").Run()
	return nil
}
