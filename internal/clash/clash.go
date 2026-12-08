package clash

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Controller struct {
	BaseURL string
	Secret  string
	client  *http.Client
}

type GroupInfo struct {
	Name  string   `json:"name"`
	Now   string   `json:"now"`
	Nodes []string `json:"nodes"`
}

func New(baseURL, secret string) *Controller {
	client, httpBase := NewHTTPClient(baseURL, 2500*time.Millisecond)
	return &Controller{
		BaseURL: httpBase,
		Secret:  strings.TrimSpace(secret),
		client:  client,
	}
}

func (c *Controller) doReq(method, path string, body any) (*http.Response, error) {
	if c.BaseURL == "" {
		return nil, fmt.Errorf("未配置 Clash 控制地址")
	}
	var reader *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, c.BaseURL+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.Secret)
	}
	return c.client.Do(req)
}

// GetPrimaryGroup discovers the main Selector proxy group and its candidate nodes.
func (c *Controller) GetPrimaryGroup() (*GroupInfo, error) {
	resp, err := c.doReq("GET", "/proxies", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Clash API HTTP %d", resp.StatusCode)
	}
	var raw struct {
		Proxies map[string]struct {
			Name string   `json:"name"`
			Type string   `json:"type"`
			Now  string   `json:"now"`
			All  []string `json:"all"`
		} `json:"proxies"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	preferred := []string{"Proxy", "PROXY", "节点选择", "国外流量", "AI", "GLOBAL"}
	for _, k := range preferred {
		if p, ok := raw.Proxies[k]; ok && p.Type == "Selector" && len(p.All) > 0 {
			return &GroupInfo{Name: k, Now: p.Now, Nodes: filterSelectable(p.All)}, nil
		}
	}
	for k, p := range raw.Proxies {
		if p.Type == "Selector" && len(p.All) > 1 && p.Now != "DIRECT" && p.Now != "REJECT" {
			return &GroupInfo{Name: k, Now: p.Now, Nodes: filterSelectable(p.All)}, nil
		}
	}
	return nil, fmt.Errorf("未找到可切换的 Clash 策略组")
}

func filterSelectable(nodes []string) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		up := strings.ToUpper(strings.TrimSpace(n))
		if up == "" || up == "DIRECT" || up == "REJECT" || up == "PASS" {
			continue
		}
		out = append(out, n)
	}
	return out
}

// SwitchNode switches a Clash Selector group to the target node.
func (c *Controller) SwitchNode(groupName, nodeName string) error {
	path := "/proxies/" + url.PathEscape(groupName)
	resp, err := c.doReq("PUT", path, map[string]string{"name": nodeName})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("切换节点失败 (HTTP %d)", resp.StatusCode)
	}
	return nil
}

// SwitchToSafeNode switches to preferredBackup if available, otherwise cycles to the next candidate node.
func (c *Controller) SwitchToSafeNode(preferredBackup string) (string, error) {
	grp, err := c.GetPrimaryGroup()
	if err != nil {
		return "", err
	}
	if len(grp.Nodes) == 0 {
		return "", fmt.Errorf("策略组 %s 中无可用代理节点", grp.Name)
	}

	target := ""
	backup := strings.TrimSpace(preferredBackup)
	if backup != "" && backup != grp.Now {
		for _, n := range grp.Nodes {
			if n == backup || strings.Contains(strings.ToLower(n), strings.ToLower(backup)) {
				target = n
				break
			}
		}
	}

	if target == "" {
		// Pick the next node in the list that isn't the current node
		curIdx := -1
		for i, n := range grp.Nodes {
			if n == grp.Now {
				curIdx = i
				break
			}
		}
		for step := 1; step <= len(grp.Nodes); step++ {
			cand := grp.Nodes[(curIdx+step)%len(grp.Nodes)]
			if cand != grp.Now {
				target = cand
				break
			}
		}
	}

	if target == "" {
		return "", fmt.Errorf("没有其他可切换的备用节点")
	}
	if err := c.SwitchNode(grp.Name, target); err != nil {
		return "", err
	}
	return target, nil
}

// CloseAllConnections kills all active connections in Clash/Mihomo (AI Kill Switch).
func (c *Controller) CloseAllConnections() error {
	resp, err := c.doReq("DELETE", "/connections", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("熔断连接失败 (HTTP %d)", resp.StatusCode)
	}
	return nil
}

// TestNodeDelay queries Clash/Mihomo native delay API for a specific node against targetURL (non-disruptive).
func (c *Controller) TestNodeDelay(nodeName, targetURL string, timeoutMs int) int {
	path := fmt.Sprintf("/proxies/%s/delay?timeout=%d&url=%s", url.PathEscape(nodeName), timeoutMs, url.QueryEscape(targetURL))
	resp, err := c.doReq("GET", path, nil)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return 0
	}
	var out struct {
		Delay int `json:"delay"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0
	}
	return out.Delay
}

func isLikelyRestrictedOrMetaNode(name string) bool {
	low := strings.ToLower(name)
	for _, kw := range []string{"剩余", "到期", "官网", "流量", "重置", "香港", "澳门", "中国", "回国", "直连", " hk", "hk ", "hong kong", "macau", "自动选择", "故障转移", "负载均衡"} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

// PickPurestNode concurrently probes candidate overseas nodes against Claude & ChatGPT
// via Clash's non-disruptive delay API, picks the fastest reachable clean node, and switches to it.
func (c *Controller) PickPurestNode() (string, int, error) {
	grp, err := c.GetPrimaryGroup()
	if err != nil {
		return "", 0, err
	}
	var cands []string
	for _, n := range grp.Nodes {
		if !isLikelyRestrictedOrMetaNode(n) {
			cands = append(cands, n)
		}
	}
	if len(cands) == 0 {
		cands = grp.Nodes
	}
	if len(cands) > 12 {
		cands = cands[:12]
	}

	type probeRes struct {
		name  string
		delay int
	}
	results := make([]probeRes, len(cands))
	var wg sync.WaitGroup
	for i, n := range cands {
		wg.Add(1)
		go func(idx int, node string) {
			defer wg.Done()
			d := c.TestNodeDelay(node, "https://claude.ai/favicon.ico", 2200)
			if d > 0 {
				results[idx] = probeRes{name: node, delay: d}
			}
		}(i, n)
	}
	wg.Wait()

	best := probeRes{}
	for _, r := range results {
		if r.delay > 0 && (best.delay == 0 || r.delay < best.delay) {
			best = r
		}
	}
	if best.name == "" {
		return "", 0, fmt.Errorf("未找到可直达 AI 的可用海外节点")
	}
	if err := c.SwitchNode(grp.Name, best.name); err != nil {
		return "", 0, err
	}
	return best.name, best.delay, nil
}
