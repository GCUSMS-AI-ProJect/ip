//go:build linux

package notify

import "os/exec"

// Send shows a desktop notification via libnotify's notify-send if available (default on Ubuntu).
func Send(title, message string) {
	bin, err := exec.LookPath("notify-send")
	if err != nil {
		return
	}
	go func() {
		_ = exec.Command(bin, "-a", "LumaIP", title, message).Run()
	}()
}
