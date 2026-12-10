//go:build darwin

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func runUpgradeCommand(cmd string, elevated bool) error {
	if strings.TrimSpace(cmd) == "" {
		return fmt.Errorf("empty upgrade command")
	}

	if !elevated {
		return exec.Command("sh", "-c", cmd).Start()
	}

	escaped := strings.ReplaceAll(cmd, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	script := fmt.Sprintf(`do shell script "%s" with administrator privileges`, escaped)
	return exec.Command("osascript", "-e", script).Start()
}
