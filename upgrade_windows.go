//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

func runUpgradeCommand(cmd string, elevated bool) error {
	if strings.TrimSpace(cmd) == "" {
		return fmt.Errorf("empty upgrade command")
	}

	c := exec.Command("cmd", "/c", cmd)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c.Start()
}
