//go:build unix && !darwin

package connect

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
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
		stateMu.Lock()
		currentCmd = nil
		currentPID = 0
		stateMu.Unlock()
		return
	}
	stateMu.Lock()
	cmd := currentCmd
	currentCmd = nil
	stateMu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		_ = cmd.Wait()
	}
}

func startOpenVPN(args []string, logFile *os.File) error {
	if runtime.GOOS == "linux" && os.Getuid() != 0 {
		tmp, needsUpdate, err := prepareGameAPIHostsFile()
		if err != nil {
			return fmt.Errorf("prepare Game API hosts: %w", err)
		}
		hostsTmp := ""
		if needsUpdate {
			hostsTmp = tmp
		}
		pid, err := helperStartOpenVPN(args, logFile.Name(), hostsTmp)
		if err != nil {
			if hostsTmp != "" {
				_ = os.Remove(hostsTmp)
			}
			return fmt.Errorf("failed to start OpenVPN: %w", err)
		}
		stateMu.Lock()
		currentCmd = nil
		currentPID = pid
		stateMu.Unlock()
		return nil
	}
	cmd := openvpnCmd(args)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start OpenVPN: %w", err)
	}
	stateMu.Lock()
	currentCmd = cmd
	currentPID = cmd.Process.Pid
	stateMu.Unlock()
	return nil
}

func openvpnCmd(args []string) *exec.Cmd {
	if os.Getuid() == 0 {
		return exec.Command("openvpn", args...)
	}
	full := append([]string{"openvpn"}, args...)
	return exec.Command("sudo", full...)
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
