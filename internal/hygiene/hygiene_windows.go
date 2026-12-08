//go:build windows

package hygiene

import (
	"net"
	"os/exec"
	"regexp"
	"syscall"
)

var ipv4Re = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)

func runHidden(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Output()
}

func getLocalDNSServers() []string {
	out, err := runHidden("netsh", "interface", "ip", "show", "dnsservers")
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var res []string
	for _, m := range ipv4Re.FindAllString(string(out), -1) {
		if ip := net.ParseIP(m); ip != nil && ip.To4() != nil && !seen[m] {
			seen[m] = true
			res = append(res, m)
		}
	}
	return res
}

// FlushDNSCache clears the Windows DNS resolver cache silently.
func FlushDNSCache() error {
	_, err := runHidden("ipconfig", "/flushdns")
	return err
}
