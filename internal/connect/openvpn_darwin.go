//go:build darwin

package connect

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func findTunnelIP() (string, bool) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", false
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		if !strings.HasPrefix(iface.Name, "tun") && !strings.HasPrefix(iface.Name, "tap") && !strings.HasPrefix(iface.Name, "utun") {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if ipNet, ok := addr.(*net.IPNet); ok {
				if ip4 := ipNet.IP.To4(); ip4 != nil {
					return ip4.String(), true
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
		stateMu.Lock()
		currentCmd, currentPID = cmd, cmd.Process.Pid
		stateMu.Unlock()
		return nil
	}

	stateMu.Lock()
	dir := tempDir
	logPath := currentLogPath
	pidPath := currentPIDPath
	stateMu.Unlock()

	scriptPath := filepath.Join(dir, "openvpn-helper.sh")
	var script strings.Builder
	script.WriteString("#!/bin/sh\nset -u\n")
	script.WriteString("cd " + shellQuote(dir) + " || exit 1\n")
	script.WriteString(shellQuote(binary))
	for _, arg := range args {
		script.WriteByte(' ')
		script.WriteString(shellQuote(arg))
	}
	script.WriteString(" >> " + shellQuote(logPath) + " 2>&1 &\n")
	script.WriteString("vpn_pid=$!\nprintf '%s' \"$$\" > " + shellQuote(filepath.Join(dir, "helper.pid")) + "\n")
	script.WriteString("printf '%s' \"$vpn_pid\" > " + shellQuote(pidPath) + "\n")
	script.WriteString("while kill -0 \"$vpn_pid\" 2>/dev/null; do\n")
	script.WriteString("  if [ -e " + shellQuote(filepath.Join(dir, "cancel")) + " ] || ! kill -0 " + strconv.Itoa(os.Getpid()) + " 2>/dev/null; then kill -TERM \"$vpn_pid\" 2>/dev/null || true; break; fi\n")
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
	if err := waitForMacPID(filepath.Join(dir, "helper.pid"), 10*time.Second); err != nil {
		return err
	}
	if err := waitForMacPID(pidPath, 10*time.Second); err != nil {
		return err
	}
	pid, err := readMacPID(pidPath)
	if err != nil {
		return fmt.Errorf("read OpenVPN PID: %w", err)
	}
	helperPID, err := readMacPID(filepath.Join(dir, "helper.pid"))
	if err != nil {
		return fmt.Errorf("read privileged helper PID: %w", err)
	}
	stateMu.Lock()
	currentPID, currentHelperPID = pid, helperPID
	stateMu.Unlock()
	return nil
}

func killCurrentProcess() {
	stateMu.Lock()
	cmd := currentCmd
	currentCmd = nil
	helperPID := currentHelperPID
	dir := tempDir
	stateMu.Unlock()

	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		_ = cmd.Wait()
	}
	if helperPID == 0 {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "cancel"), []byte("1"), 0600)
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if !macProcessAlive(helperPID) {
			stateMu.Lock()
			currentHelperPID = 0
			currentPID = 0
			stateMu.Unlock()
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	// Keep helper files until its monitor exits; deleting them early can orphan OpenVPN.
	stateMu.Lock()
	skipCleanup = true
	stateMu.Unlock()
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
