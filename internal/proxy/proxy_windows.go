//go:build windows

package proxy

import (
	"net"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func detectOS() Status {
	var st Status

	// 1. Read Windows Internet Settings system proxy
	k, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		registry.QUERY_VALUE,
	)
	if err == nil {
		defer k.Close()
		enabled, _, errE := k.GetIntegerValue("ProxyEnable")
		server, _, errS := k.GetStringValue("ProxyServer")
		if errE == nil && enabled == 1 && errS == nil && strings.TrimSpace(server) != "" {
			st.Mode = "system_proxy"
			st.ProxyAddress = parseWinProxyServer(server)
		}
	}

	// 2. Detect active TUN adapters (Clash / Mihomo / sing-box / Wintun / WireGuard)
	if ifaces, err := net.Interfaces(); err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			low := strings.ToLower(iface.Name)
			if strings.Contains(low, "clash") ||
				strings.Contains(low, "meta") ||
				strings.Contains(low, "mihomo") ||
				strings.Contains(low, "sing") ||
				strings.Contains(low, "wintun") ||
				strings.Contains(low, "tun") ||
				strings.Contains(low, "wireguard") ||
				strings.Contains(low, "v2ray") {
				st.TunInterface = iface.Name
				break
			}
		}
	}

	return st
}

func parseWinProxyServer(raw string) string {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "=") {
		return raw
	}
	// Format like "http=127.0.0.1:7890;https=127.0.0.1:7890;socks=127.0.0.1:7891"
	parts := strings.Split(raw, ";")
	var fallback string
	for _, p := range parts {
		kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(kv[0]))
		v := strings.TrimSpace(kv[1])
		if k == "https" || k == "http" {
			return v
		}
		if fallback == "" {
			fallback = v
		}
	}
	return fallback
}
