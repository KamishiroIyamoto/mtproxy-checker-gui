//go:build linux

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

	if _, err := exec.LookPath("pkexec"); err == nil {
		if err := exec.Command("pkexec", "sh", "-c", cmd).Start(); err == nil {
			return nil
		}
	}

	return runInLinuxTerminal("sudo " + cmd)
}

func runInLinuxTerminal(cmd string) error {
	script := cmd + `; echo; read -r -p "Press Enter to close..."`
	quoted := "bash -c " + shellQuote(script)

	candidates := []struct {
		name string
		args []string
	}{
		{"gnome-terminal", []string{"--", "bash", "-c", script}},
		{"konsole", []string{"-e", "bash", "-c", script}},
		{"xfce4-terminal", []string{"-e", quoted}},
		{"lxterminal", []string{"-e", "bash", "-c", script}},
		{"alacritty", []string{"-e", "bash", "-c", script}},
		{"kitty", []string{"bash", "-c", script}},
		{"x-terminal-emulator", []string{"-e", quoted}},
		{"xterm", []string{"-e", "bash", "-c", script}},
	}

	var found []string
	for _, c := range candidates {
		if _, err := exec.LookPath(c.name); err != nil {
			continue
		}
		found = append(found, c.name)
		if err := exec.Command(c.name, c.args...).Start(); err == nil {
			return nil
		}
	}
	if len(found) == 0 {
		return fmt.Errorf("no terminal emulator found")
	}
	return fmt.Errorf("could not start any of the found terminals: %s", strings.Join(found, ", "))
}
