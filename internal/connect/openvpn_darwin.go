//go:build darwin

package connect

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func findTunnelIP() (string, bool) {
	out, err := exec.Command("ifconfig").Output()
	if err != nil {
		return "", false
	}
	lines := strings.Split(string(out), "\n")
	var currentIface string
	for _, line := range lines {

		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && strings.Contains(line, ":") {
			currentIface = strings.SplitN(line, ":", 2)[0]
			continue
		}
		if strings.HasPrefix(currentIface, "tun") || strings.HasPrefix(currentIface, "tap") || strings.HasPrefix(currentIface, "utun") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "inet ") {
				fields := strings.Fields(trimmed)
				if len(fields) >= 2 {
					return fields[1], true
				}
			}
		}
	}
	return "", false
}

func openvpnBinaryDarwin() (string, error) {
	if binary, err := exec.LookPath("openvpn"); err == nil {
		return binary, nil
	}
	for _, binary := range []string{"/opt/homebrew/sbin/openvpn", "/opt/homebrew/bin/openvpn", "/usr/local/sbin/openvpn", "/usr/local/bin/openvpn", "/opt/local/sbin/openvpn"} {
		if info, err := os.Stat(binary); err == nil && !info.IsDir() {
			return binary, nil
		}
	}
	return "", fmt.Errorf("openvpn not found: install it with Homebrew (brew install openvpn) or your package manager")
}

func checkOpenVPN() error {
	if _, err := openvpnBinaryDarwin(); err != nil {
		return err
	}
	if _, err := exec.LookPath("osascript"); err != nil {
		return fmt.Errorf("osascript is required for administrator authorization on macOS: %w", err)
	}
	return nil
}

func ensureElevation() error {
	if os.Geteuid() == 0 {
		return nil
	}
	if _, err := exec.LookPath("osascript"); err != nil {
		return fmt.Errorf("osascript is required to request administrator authorization: %w", err)
	}
	return nil
}

func startOpenVPN(args []string, logFile *os.File) error {
	binary, err := openvpnBinaryDarwin()
	if err != nil {
		return err
	}
	if os.Geteuid() == 0 {
		cmd := exec.Command(binary, args...)
		cmd.Stdout, cmd.Stderr = logFile, logFile
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("start OpenVPN: %w", err)
		}
		currentCmd, currentPID = cmd, cmd.Process.Pid
		return nil
	}

	scriptPath := filepath.Join(tempDir, "openvpn-helper.sh")
	var script strings.Builder
	script.WriteString("#!/bin/sh\nset -u\n")
	script.WriteString("cd " + shellQuote(tempDir) + " || exit 1\n")
	script.WriteString(shellQuote(binary))
	for _, arg := range args {
		script.WriteByte(' ')
		script.WriteString(shellQuote(arg))
	}
	script.WriteString(" >> " + shellQuote(currentLogPath) + " 2>&1 &\n")
	script.WriteString("vpn_pid=$!\nprintf '%s' \"$$\" > " + shellQuote(filepath.Join(tempDir, "helper.pid")) + "\n")
	script.WriteString("printf '%s' \"$vpn_pid\" > " + shellQuote(currentPIDPath) + "\n")
	script.WriteString("while kill -0 \"$vpn_pid\" 2>/dev/null; do\n")
	script.WriteString("  if [ -e " + shellQuote(filepath.Join(tempDir, "cancel")) + " ] || ! kill -0 " + strconv.Itoa(os.Getpid()) + " 2>/dev/null; then kill -TERM \"$vpn_pid\" 2>/dev/null || true; break; fi\n")
	script.WriteString("  sleep 1\ndone\nwait \"$vpn_pid\" 2>/dev/null || true\n")
	if err := os.WriteFile(scriptPath, []byte(script.String()), 0700); err != nil {
		return fmt.Errorf("write privileged OpenVPN helper: %w", err)
	}

	command := "/bin/sh " + shellQuote(scriptPath) + " >/dev/null 2>&1 &"
	appleScript := "do shell script " + strconv.Quote(command) + " with administrator privileges"
	cmd := exec.Command("/usr/bin/osascript", "-e", appleScript)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("administrator authorization or OpenVPN startup failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	if err := waitForMacPID(filepath.Join(tempDir, "helper.pid"), 10*time.Second); err != nil {
		return err
	}
	if err := waitForMacPID(currentPIDPath, 10*time.Second); err != nil {
		return err
	}
	pid, err := readMacPID(currentPIDPath)
	if err != nil {
		return fmt.Errorf("read OpenVPN PID: %w", err)
	}
	helperPID, err := readMacPID(filepath.Join(tempDir, "helper.pid"))
	if err != nil {
		return fmt.Errorf("read privileged helper PID: %w", err)
	}
	currentPID, currentHelperPID = pid, helperPID
	return nil
}

func killCurrentProcess() {
	if currentCmd != nil && currentCmd.Process != nil {
		_ = currentCmd.Process.Signal(syscall.SIGTERM)
		_ = currentCmd.Wait()
		currentCmd = nil
	}
	if currentHelperPID == 0 {
		return
	}
	_ = os.WriteFile(filepath.Join(tempDir, "cancel"), []byte("1"), 0600)
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if !macProcessAlive(currentHelperPID) {
			currentHelperPID = 0
			currentPID = 0
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	// Keep helper files until its monitor exits; deleting them early can orphan OpenVPN.
	skipCleanup = true
}

func waitForMacPID(path string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("privileged OpenVPN helper did not start within %s", timeout)
}

func readMacPID(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return 0, fmt.Errorf("invalid PID in %s", filepath.Base(path))
	}
	return pid, nil
}

func macProcessAlive(pid int) bool { return syscall.Kill(pid, 0) == nil }

func shellQuote(value string) string { return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'" }
