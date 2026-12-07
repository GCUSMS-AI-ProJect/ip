//go:build darwin

package proxy

import (
	"net"
	"os/exec"
	"strings"
)

func detectOS() Status {
	var st Status

	// 1. Read macOS system proxy via scutil --proxy
	out, err := exec.Command("scutil", "--proxy").Output()
	if err == nil {
		kv := map[string]string{}
		for _, line := range strings.Split(string(out), "\n") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				kv[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
			}
		}
		if kv["HTTPEnable"] == "1" && kv["HTTPProxy"] != "" {
			st.Mode = "system_proxy"
			st.ProxyAddress = kv["HTTPProxy"] + ":" + kv["HTTPPort"]
		} else if kv["HTTPSEnable"] == "1" && kv["HTTPSProxy"] != "" {
			st.Mode = "system_proxy"
			st.ProxyAddress = kv["HTTPSProxy"] + ":" + kv["HTTPSPort"]
		} else if kv["SOCKSEnable"] == "1" && kv["SOCKSProxy"] != "" {
			st.Mode = "system_proxy"
			st.ProxyAddress = "socks5://" + kv["SOCKSProxy"] + ":" + kv["SOCKSPort"]
		}
	}

	// 2. Detect active utun interface with an IPv4 address (Clash / Surge / Sing-box TUN)
	if ifaces, err := net.Interfaces(); err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || !strings.HasPrefix(iface.Name, "utun") {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, a := range addrs {
				if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP.To4() != nil && !ipNet.IP.IsLoopback() {
					st.TunInterface = iface.Name
					break
				}
			}
			if st.TunInterface != "" {
				break
			}
		}
	}

	return st
}
