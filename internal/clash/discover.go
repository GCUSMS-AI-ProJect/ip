package clash

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type DiscoveredEndpoint struct {
	URL    string
	Secret string
	Label  string
}

// DiscoverLocalConfigs inspects common Clash Verge Rev / Mihomo Party / Clash config files
// to automatically locate TCP, Windows Named Pipe, or macOS Unix Socket controller endpoints.
func DiscoverLocalConfigs() []DiscoveredEndpoint {
	var paths []string
	cfgDir, _ := os.UserConfigDir()
	homeDir, _ := os.UserHomeDir()

	if cfgDir != "" {
		paths = append(paths,
			filepath.Join(cfgDir, "io.github.clash-verge-rev.clash-verge-rev", "clash-verge.yaml"),
			filepath.Join(cfgDir, "clash-verge", "clash-verge.yaml"),
			filepath.Join(cfgDir, "sparkle", "work", "config.yaml"),
			filepath.Join(cfgDir, "sparkle", "config.yaml"),
			filepath.Join(cfgDir, "mihomo-party", "work", "config.yaml"),
			filepath.Join(cfgDir, "mihomo-party", "config.yaml"),
			filepath.Join(cfgDir, "com.follow", "clash", "config.yaml"),
			filepath.Join(cfgDir, "clash-nyanpasu", "clash-config.yaml"),
			filepath.Join(cfgDir, "com.west2online.ClashXPro", "config.yaml"),
		)
	}
	if homeDir != "" {
		paths = append(paths,
			filepath.Join(homeDir, ".config", "clash", "config.yaml"),
			filepath.Join(homeDir, ".config", "mihomo", "config.yaml"),
			filepath.Join(homeDir, ".config", "clash.meta", "config.yaml"),
		)
	}

	var out []DiscoveredEndpoint
	seen := map[string]bool{}
	firstSecret := ""

	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var extCtrl, extPipe, extUnix, secret string
		for _, rawLine := range strings.Split(string(data), "\n") {
			line := strings.TrimSpace(rawLine)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			// Only parse top-level keys (not indented sub-keys)
			if rawLine != "" && (rawLine[0] == ' ' || rawLine[0] == '\t') {
				continue
			}
			k, v, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			k = strings.TrimSpace(k)
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			switch k {
			case "external-controller":
				extCtrl = v
			case "external-controller-pipe":
				extPipe = v
			case "external-controller-unix":
				extUnix = v
			case "secret":
				secret = v
				if firstSecret == "" && v != "" {
					firstSecret = v
				}
			}
		}

		add := func(u, lbl string) {
			if u == "" || seen[u] {
				return
			}
			seen[u] = true
			out = append(out, DiscoveredEndpoint{URL: u, Secret: secret, Label: lbl})
		}

		if extCtrl != "" {
			u := extCtrl
			if strings.HasPrefix(u, ":") {
				u = "127.0.0.1" + u
			}
			if !strings.Contains(u, "://") {
				u = "http://" + u
			}
			add(u, extCtrl)
		}
		if runtime.GOOS == "windows" && extPipe != "" {
			add("pipe://"+extPipe, "Clash Pipe")
		}
		if runtime.GOOS != "windows" && extUnix != "" {
			add("unix://"+extUnix, "Clash Socket")
		}
	}

	// Also append live runtime Named Pipes (Windows Service/Sidecar mode) or Unix Sockets (macOS)
	for _, sock := range discoverRuntimeSockets() {
		if !seen[sock] {
			seen[sock] = true
			out = append(out, DiscoveredEndpoint{URL: sock, Secret: firstSecret, Label: "Clash Pipe"})
		}
	}
	return out
}
