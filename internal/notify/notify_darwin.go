//go:build darwin

package notify

import (
	"fmt"
	"os/exec"
	"strings"
)

func Send(title, message string) {
	t := strings.ReplaceAll(title, `"`, `\"`)
	m := strings.ReplaceAll(message, `"`, `\"`)
	script := fmt.Sprintf(`display notification "%s" with title "%s"`, m, t)
	go func() {
		_ = exec.Command("osascript", "-e", script).Run()
	}()
}
