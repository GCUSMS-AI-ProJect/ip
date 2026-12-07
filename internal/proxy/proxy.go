package proxy

import (
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Status struct {
	Mode          string `json:"mode"`            // "system_proxy" | "tun" | "direct"
	Label         string `json:"label"`           // Human-readable summary
	ProxyAddress  string `json:"proxy_address"`   // e.g. "127.0.0.1:7890"
	TunInterface  string `json:"tun_interface"`   // e.g. "Meta" / "Mihomo" / "utun3"
	ClashDetected bool   `json:"clash_detected"`
	ClashNode     string `json:"clash_node"`      // Currently selected node if Clash API reachable
	ClashVersion  string `json:"clash_version"`
}

// Detect inspects OS proxy settings, TUN adapters, and optional Clash/Mihomo controller.
func Detect(clashAPI, clashSecret string) Status {
	st := detectOS()

	// Optionally query Clash / Mihomo External Controller (non-intrusive, 800ms timeout)
	if clashAPI != "" {
		if ver, node := probeClash(clashAPI, clashSecret); ver != "" {
			st.ClashDetected = true
			st.ClashVersion = ver
			st.ClashNode = node
		}
	}

	if st.Mode == "system_proxy" && st.TunInterface != "" {
		st.Label = "系统代理 (" + st.ProxyAddress + ") + TUN (" + st.TunInterface + ")"
	} else if st.Mode == "system_proxy" {
		st.Label = "系统代理 · " + st.ProxyAddress
	} else if st.TunInterface != "" {
		st.Mode = "tun"
		st.Label = "TUN 虚拟网卡 · " + st.TunInterface
	} else {
		st.Mode = "direct"
		st.Label = "直连（未检测到系统代理）"
	}

	if st.ClashNode != "" {
		st.Label += " · " + st.ClashNode
	}
	return st
}

// BuildHTTPClient returns an http.Client that routes through the detected system proxy if active.
func BuildHTTPClient(st Status, timeout time.Duration) *http.Client {
	tr := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   4 * time.Second,
			KeepAlive: 15 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   4 * time.Second,
		ResponseHeaderTimeout: timeout,
		DisableKeepAlives:     true,
	}

	if st.ProxyAddress != "" {
		raw := st.ProxyAddress
		if !strings.Contains(raw, "://") {
			raw = "http://" + raw
		}
		if u, err := url.Parse(raw); err == nil {
			tr.Proxy = http.ProxyURL(u)
		}
	} else {
		tr.Proxy = http.ProxyFromEnvironment
	}

	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}
}

func probeClash(apiBase, secret string) (string, string) {
	base := strings.TrimRight(apiBase, "/")
	client := &http.Client{Timeout: 700 * time.Millisecond}

	req, err := http.NewRequest("GET", base+"/version", nil)
	if err != nil {
		return "", ""
	}
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != 200 {
		if resp != nil {
			resp.Body.Close()
		}
		return "", ""
	}
	var verObj struct {
		Version string `json:"version"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&verObj)
	resp.Body.Close()
	if verObj.Version == "" {
		return "", ""
	}

	// Read active selector node name (commonly "Proxy" / "PROXY" / "节点选择")
	req2, err := http.NewRequest("GET", base+"/proxies", nil)
	if err != nil {
		return verObj.Version, ""
	}
	if secret != "" {
		req2.Header.Set("Authorization", "Bearer "+secret)
	}
	resp2, err := client.Do(req2)
	if err != nil || resp2.StatusCode != 200 {
		if resp2 != nil {
			resp2.Body.Close()
		}
		return verObj.Version, ""
	}
	defer resp2.Body.Close()

	var pObj struct {
		Proxies map[string]struct {
			Type string `json:"type"`
			Now  string `json:"now"`
		} `json:"proxies"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&pObj); err != nil {
		return verObj.Version, ""
	}

	preferred := []string{"Proxy", "PROXY", "节点选择", "全球直连", "GLOBAL"}
	for _, k := range preferred {
		if p, ok := pObj.Proxies[k]; ok && p.Now != "" && p.Now != "DIRECT" {
			return verObj.Version, p.Now
		}
	}
	for _, p := range pObj.Proxies {
		if p.Type == "Selector" && p.Now != "" && p.Now != "DIRECT" && p.Now != "REJECT" {
			return verObj.Version, p.Now
		}
	}
	return verObj.Version, ""
}
