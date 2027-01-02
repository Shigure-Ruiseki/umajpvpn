//go:build unix && !darwin

package connect

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

func checkOpenVPN() error {
	if _, err := exec.LookPath("openvpn"); err != nil {
		return fmt.Errorf("openvpn not found: install it first (e.g. 'sudo pacman -S openvpn' or 'brew install openvpn')")
	}
	return nil
}

func killCurrentProcess() {
	if runtime.GOOS == "linux" && os.Getuid() != 0 {
		_ = helperStopOpenVPN()
		currentCmd = nil
		currentPID = 0
		return
	}
	if currentCmd != nil && currentCmd.Process != nil {
		_ = currentCmd.Process.Signal(syscall.SIGTERM)
		_ = currentCmd.Wait()
	}
}

func startOpenVPN(args []string, logFile *os.File) error {
	if runtime.GOOS == "linux" && os.Getuid() != 0 {
		hostsTmp := ""
		if tmp, needsUpdate, err := prepareGameAPIHostsFile(); err == nil && needsUpdate {
			hostsTmp = tmp
		}
		pid, err := helperStartOpenVPN(args, logFile.Name(), hostsTmp)
		if err != nil {
			if hostsTmp != "" {
				_ = os.Remove(hostsTmp)
			}
			return fmt.Errorf("failed to start OpenVPN: %w", err)
		}
		currentCmd = nil
		currentPID = pid
		return nil
	}
	cmd := openvpnCmd(args)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start OpenVPN: %w", err)
	}
	currentCmd = cmd
	currentPID = cmd.Process.Pid
	return nil
}

func openvpnCmd(args []string) *exec.Cmd {
	if os.Getuid() == 0 {
		return exec.Command("openvpn", args...)
	}
	if runtime.GOOS == "linux" {
		if binary, err := exec.LookPath("openvpn"); err == nil {
			if scriptPath, err := writeLinuxConnectScript(binary, args); err == nil {
				return exec.Command("pkexec", "/bin/sh", scriptPath)
			}
			return exec.Command("pkexec", append([]string{binary}, args...)...)
		}
	}
	full := append([]string{"openvpn"}, args...)
	return exec.Command("sudo", full...)
}

func writeLinuxConnectScript(openvpnBinary string, args []string) (string, error) {
	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	b.WriteString("set -e\n")
	// Terminate any previous umajpvpn OpenVPN processes before starting the new one.
	b.WriteString("pkill -TERM -f 'openvpn.*umajpvpn-' 2>/dev/null || true\n")
	b.WriteString("i=0\n")
	b.WriteString("while [ \"$i\" -lt 20 ] && pgrep -f 'openvpn.*umajpvpn-' >/dev/null 2>&1; do\n")
	b.WriteString("  sleep 0.1\n")
	b.WriteString("  i=$((i + 1))\n")
	b.WriteString("done\n")
	b.WriteString("pkill -KILL -f 'openvpn.*umajpvpn-' 2>/dev/null || true\n")
	if hostsTmp, needsUpdate, err := prepareGameAPIHostsFile(); err == nil && needsUpdate {
		b.WriteString(fmt.Sprintf("install -m 0644 %s /etc/hosts\n", shellQuote(hostsTmp)))
		b.WriteString(fmt.Sprintf("rm -f %s\n", shellQuote(hostsTmp)))
	}
	b.WriteString("exec ")
	b.WriteString(shellQuote(openvpnBinary))
	for _, arg := range args {
		b.WriteByte(' ')
		b.WriteString(shellQuote(arg))
	}
	b.WriteByte('\n')

	dir := tempDir
	if dir == "" {
		dir = os.TempDir()
	}
	scriptPath := filepath.Join(dir, "connect.sh")
	if err := os.WriteFile(scriptPath, []byte(b.String()), 0700); err != nil {
		return "", err
	}
	return scriptPath, nil
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func ensureElevation() error {
	if os.Getuid() == 0 {
		return nil
	}
	if runtime.GOOS == "linux" {
		return InitElevation()
	}
	if err := exec.Command("sudo", "-n", "true").Run(); err != nil {
		return fmt.Errorf("sudo credentials expired: run 'sudo -v' again")
	}
	return nil
}
