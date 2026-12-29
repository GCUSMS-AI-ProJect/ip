//go:build linux

package proxy

import (
	"net"
	"net/url"
	"os"
	"os/exec"
	"strings"
)

func gsettingsVal(schema, key string) string {
	out, err := exec.Command("gsettings", "get", schema, key).Output()
	if err != nil {
		return ""
	}
	return strings.Trim(strings.TrimSpace(string(out)), "'\"")
}

func detectOS() Status {
	var st Status

	// 1. Read GNOME / Ubuntu desktop system proxy via gsettings
	if gsettingsVal("org.gnome.system.proxy", "mode") == "manual" {
		httpHost := gsettingsVal("org.gnome.system.proxy.http", "host")
		httpPort := gsettingsVal("org.gnome.system.proxy.http", "port")
		httpsHost := gsettingsVal("org.gnome.system.proxy.https", "host")
		httpsPort := gsettingsVal("org.gnome.system.proxy.https", "port")
		socksHost := gsettingsVal("org.gnome.system.proxy.socks", "host")
		socksPort := gsettingsVal("org.gnome.system.proxy.socks", "port")

		if httpHost != "" && httpPort != "" && httpPort != "0" {
			st.Mode = "system_proxy"
			st.ProxyAddress = httpHost + ":" + httpPort
		} else if httpsHost != "" && httpsPort != "" && httpsPort != "0" {
			st.Mode = "system_proxy"
			st.ProxyAddress = httpsHost + ":" + httpsPort
		} else if socksHost != "" && socksPort != "" && socksPort != "0" {
			st.Mode = "system_proxy"
			st.ProxyAddress = "socks5://" + socksHost + ":" + socksPort
		}
	}

	// 2. Fallback to standard Linux proxy environment variables
	if st.ProxyAddress == "" {
		for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
			v := strings.TrimSpace(os.Getenv(k))
			if v == "" {
				continue
			}
			st.Mode = "system_proxy"
			if u, err := url.Parse(v); err == nil && u.Host != "" {
				if strings.HasPrefix(u.Scheme, "socks") {
					st.ProxyAddress = u.Scheme + "://" + u.Host
				} else {
					st.ProxyAddress = u.Host
				}
			} else {
				st.ProxyAddress = v
			}
			break
		}
	}

	// 3. Detect active TUN adapters across mainstream Linux proxy & VPN clients
	if ifaces, err := net.Interfaces(); err == nil {
		tunKeywords := []string{
			"mihomo", "meta", "clash", "sparkle", "flclash", "nyanpasu",
			"sing", "hiddify", "nekobox", "nekoray", "utun", "tun",
			"wg", "wireguard", "tailscale", "warp", "outline",
		}
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			low := strings.ToLower(iface.Name)
			matched := false
			for _, kw := range tunKeywords {
				if strings.Contains(low, kw) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, a := range addrs {
				if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP != nil && !ipNet.IP.IsLoopback() && ipNet.IP.To4() != nil {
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
