package proxy

import (
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"prism-mini/internal/clash"
)

type Status struct {
	Mode          string `json:"mode"`            // "system_proxy" | "tun" | "direct"
	Label         string `json:"label"`           // Human-readable summary
	ProxyAddress  string `json:"proxy_address"`   // e.g. "127.0.0.1:7890"
	TunInterface  string `json:"tun_interface"`   // e.g. "Meta" / "Mihomo" / "utun3"
	ClashDetected bool   `json:"clash_detected"`
	ClashAPI      string `json:"clash_api"`       // Auto-detected or configured working controller URL
	ClashSecret   string `json:"-"`               // Auto-discovered secret (kept in memory only)
	ClashNode     string `json:"clash_node"`      // Currently selected node if Clash API reachable
	ClashVersion  string `json:"clash_version"`
}

var commonClashAPIs = []string{
	"http://127.0.0.1:9090",  // Clash / Mihomo / Stash / ClashX / Nyanpasu / v2rayN default
	"http://127.0.0.1:9097",  // Clash Verge Rev default
	"http://127.0.0.1:47890", // FlClash default
	"http://127.0.0.1:16756", // Hiddify (sing-box Clash API) default
	"http://127.0.0.1:9099",  // Mihomo Party / Sparkle / ClashX Meta
	"http://127.0.0.1:29758", // Mihomo Party alt
	"http://127.0.0.1:53013", // Clash Verge alt
	"http://127.0.0.1:19090", // Sing-box / custom
	"http://127.0.0.1:36592", // ClashX / Meta alt
	"http://127.0.0.1:9095",  // NekoBox / v2rayN alt
	"http://127.0.0.1:9091",  // Alt controller port
}

// Detect inspects OS proxy settings, TUN adapters, and auto-discovers Clash/Mihomo controller.
func Detect(clashAPI, clashSecret string) Status {
	st := detectOS()

	// 1. Try user-configured Clash API first
	if strings.TrimSpace(clashAPI) != "" {
		if ver, node := probeClash(clashAPI, clashSecret); ver != "" {
			st.ClashDetected = true
			st.ClashAPI = strings.TrimRight(strings.TrimSpace(clashAPI), "/")
			st.ClashSecret = clashSecret
			st.ClashVersion = ver
			st.ClashNode = node
		}
	}

	// 2. Auto-discover from local Clash Verge Rev / Mihomo Party / Clash configs (supports Named Pipe / Unix Socket / Secret)
	if !st.ClashDetected {
		for _, ep := range clash.DiscoverLocalConfigs() {
			sec := ep.Secret
			if sec == "" {
				sec = clashSecret
			}
			// Try both discovered secret and empty secret (some pipes don't enforce secret)
			for _, trySec := range []string{sec, ""} {
				if ver, node := probeClash(ep.URL, trySec); ver != "" {
					st.ClashDetected = true
					st.ClashAPI = ep.URL
					st.ClashSecret = trySec
					st.ClashVersion = ver
					st.ClashNode = node
					break
				}
			}
			if st.ClashDetected {
				break
			}
		}
	}

	// 3. Fallback: concurrently auto-scan common local Clash / Mihomo / Verge TCP ports
	if !st.ClashDetected {
		if api, ver, node := autoScanClash(clashSecret, clashAPI); ver != "" {
			st.ClashDetected = true
			st.ClashAPI = api
			st.ClashSecret = clashSecret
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
		// A slow node can need longer than 4s for the TLS handshake alone; never cut it
		// shorter than the overall request budget.
		TLSHandshakeTimeout:   max(4*time.Second, timeout),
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

func autoScanClash(secret, skipAPI string) (string, string, string) {
	skip := strings.TrimRight(strings.TrimSpace(skipAPI), "/")
	type res struct {
		api  string
		ver  string
		node string
	}
	results := make([]res, len(commonClashAPIs))
	var wg sync.WaitGroup
	for i, candidate := range commonClashAPIs {
		if candidate == skip {
			continue
		}
		wg.Add(1)
		go func(idx int, api string) {
			defer wg.Done()
			if ver, node := probeClash(api, secret); ver != "" {
				results[idx] = res{api: api, ver: ver, node: node}
			}
		}(i, candidate)
	}
	wg.Wait()
	for _, r := range results {
		if r.ver != "" {
			return r.api, r.ver, r.node
		}
	}
	return "", "", ""
}

func probeClash(apiBase, secret string) (string, string) {
	client, base := clash.NewHTTPClient(apiBase, 600*time.Millisecond)
	if base == "" {
		return "", ""
	}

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
