package connect

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxLogTailBytes = 64 * 1024

var (
	stateMu sync.Mutex

	tempDir string

	currentFile       string
	currentLogPath    string
	currentPIDPath    string
	currentAuthPath   string
	currentStatusPath string
	currentPID        int
	currentHelperPID  int
	skipCleanup       bool

	cancelCh   chan struct{}
	currentCmd *exec.Cmd
)

var ErrCancelConnect = errors.New("connection cancelled")

func isCancelled(ch chan struct{}) bool {
	if ch == nil {
		return true
	}
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func Connect(hostname string, ovpnConfig []byte) (int, error) {
	logEvent("info", fmt.Sprintf("Preparing VPN connection · %s", hostname))
	if err := checkOpenVPN(); err != nil {
		logEvent("error", fmt.Sprintf("OpenVPN preflight failed · %v", err))
		return 0, err
	}

	ch := make(chan struct{})
	stateMu.Lock()
	cancelCh = ch
	stateMu.Unlock()

	if err := prepareTempDir(); err != nil {
		return 0, err
	}

	stateMu.Lock()
	dir := tempDir
	cfgPath := filepath.Join(dir, "config.ovpn")
	logPath := filepath.Join(dir, "openvpn.log")
	pidPath := filepath.Join(dir, "openvpn.pid")
	authPath := filepath.Join(dir, "openvpn.auth")
	statusPath := filepath.Join(dir, "openvpn.status")
	currentFile = cfgPath
	currentLogPath = logPath
	currentPIDPath = pidPath
	currentAuthPath = authPath
	currentStatusPath = statusPath
	currentPID = 0
	stateMu.Unlock()

	logEvent("info", "Requesting administrator privileges")
	if err := ensureElevation(); err != nil {
		logEvent("error", fmt.Sprintf("Administrator authorization failed · %v", err))
		cleanupFiles()
		return 0, err
	}
	if isCancelled(ch) {
		cleanupFiles()
		return 0, ErrCancelConnect
	}
	if runtime.GOOS != "linux" || os.Getuid() == 0 {
		logEvent("info", "Preparing Game API host routing")
		if err := ensureGameAPIHosts(); err != nil {
			logEvent("error", fmt.Sprintf("Game API host preparation failed · %v", err))
			cleanupFiles()
			return 0, err
		}
	} else {
		logEvent("info", "Game API host routing will be applied in the single elevated launch")
	}
	if isCancelled(ch) {
		cleanupFiles()
		return 0, ErrCancelConnect
	}

	sanitized := sanitizeConfig(ovpnConfig)
	if err := os.WriteFile(cfgPath, sanitized, 0600); err != nil {
		cleanupFiles()
		return 0, fmt.Errorf("failed to write OVPN config: %w", err)
	}

	args := []string{
		"--config", cfgPath,
		"--verb", "4",
		"--status", statusPath, "2",
		"--route-nopull",
		"--route", gameAPIHostname,
	}
	if cipher := extractCipher(ovpnConfig); cipher != "" {
		args = append(args,
			"--data-ciphers", "DEFAULT:"+cipher,
			"--data-ciphers-fallback", cipher,
		)
	} else {
		args = append(args,
			"--data-ciphers", "DEFAULT:AES-128-CBC",
			"--data-ciphers-fallback", "AES-128-CBC",
		)
	}
	if needsAuth(ovpnConfig) {
		if err := os.WriteFile(authPath, []byte("vpn\nvpn\n"), 0600); err != nil {
			cleanupFiles()
			return 0, fmt.Errorf("failed to write auth file: %w", err)
		}
		args = append(args, "--auth-user-pass", authPath)
	}

	logFile, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		cleanupFiles()
		return 0, fmt.Errorf("failed to open log file: %w", err)
	}
	defer logFile.Close()

	if isCancelled(ch) {
		cleanupFiles()
		return 0, ErrCancelConnect
	}

	logEvent("info", "Starting OpenVPN process")
	if err := startOpenVPN(args, logFile); err != nil {
		logEvent("error", fmt.Sprintf("OpenVPN failed to start · %v", err))
		cleanupFiles()
		return 0, err
	}
	if isCancelled(ch) {
		killCurrentProcess()
		cleanupFiles()
		return 0, ErrCancelConnect
	}

	stateMu.Lock()
	pid := currentPID
	stateMu.Unlock()
	logEvent("info", fmt.Sprintf("OpenVPN process started · PID %d", pid))

	_ = os.WriteFile(pidPath, []byte(strconv.Itoa(pid)), 0644)
	return pid, nil
}

func Cancel() {
	stateMu.Lock()
	if cancelCh != nil {
		close(cancelCh)
		cancelCh = nil
	}
	stateMu.Unlock()
	killCurrentProcess()
	cleanupFiles()
}

func WaitForTunnel() (string, error) {
	stateMu.Lock()
	ch := cancelCh
	stateMu.Unlock()
	if ch == nil {
		return "", ErrCancelConnect
	}

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	deadline := time.After(30 * time.Second)

	for {
		select {
		case <-ch:
			return "", ErrCancelConnect

		case <-deadline:
			logEvent("error", "Connection timed out · VPN tunnel was not established within 30 seconds")
			if err := logError(); err != nil {
				return "", err
			}
			if line := lastLogLine(); line != "" {
				return "", fmt.Errorf("timeout: tunnel did not come up within 30s (last log: %s)", line)
			}
			return "", fmt.Errorf("timeout: tunnel did not come up within 30s")

		case <-ticker.C:
			if err := logError(); err != nil {
				return "", err
			}
			if ip, ok := findTunnelIP(); ok {
				logEvent("success", fmt.Sprintf("VPN tunnel established · assigned IP %s", ip))
				logEvent("info", "Checking Uma Musume Game API connectivity through VPN relay")
				if err := CheckGameAPI(); err != nil {
					logEvent("error", fmt.Sprintf("Game API connectivity check failed · %v", err))
					logEvent("info", "Disconnecting VPN because Game API validation failed")
					_ = Disconnect()
					logEvent("error", "VPN connection rejected · Game API is not reachable through this relay")
					return "", err
				}
				logEvent("success", "Game API is reachable through this VPN relay")
				return ip, nil
			}
		}
	}
}

func Disconnect() error {
	logEvent("info", "Stopping OpenVPN process")
	Cancel()
	return nil
}

func prepareTempDir() error {
	dir, err := os.MkdirTemp("", "umajpvpn-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	stateMu.Lock()
	tempDir = dir
	stateMu.Unlock()
	return nil
}

func cleanupFiles() {
	stateMu.Lock()
	dir := tempDir
	skip := skipCleanup
	if !skip {
		tempDir = ""
	}
	currentFile = ""
	currentLogPath = ""
	currentPIDPath = ""
	currentAuthPath = ""
	currentStatusPath = ""
	currentPID = 0
	currentHelperPID = 0
	currentCmd = nil
	skipCleanup = false
	stateMu.Unlock()

	if dir != "" && !skip {
		_ = os.RemoveAll(dir)
	}
}

func needsAuth(ovpnConfig []byte) bool {
	for _, line := range strings.Split(string(ovpnConfig), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 1 && strings.EqualFold(fields[0], "auth-user-pass") {
			return true
		}
	}
	return false
}

func logError() error {
	lines := readLogLines()
	if len(lines) == 0 {
		return nil
	}
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.Contains(lower, "failed to negotiate cipher"):
			return fmt.Errorf("cipher negotiation failed: allow AES-128-CBC")
		case strings.Contains(lower, "auth-failure"),
			strings.Contains(lower, "auth failure"),
			strings.Contains(lower, "auth_failed"),
			strings.Contains(lower, "authentication failed"):
			return fmt.Errorf("auth failed: use username/password vpn/vpn")
		case strings.Contains(lower, "tls error"):
			return fmt.Errorf("tls error: %s", line)
		case strings.Contains(lower, "cannot resolve"):
			return fmt.Errorf("dns error: %s", line)
		case strings.Contains(lower, "connection reset"):
			return fmt.Errorf("connection reset: %s", line)
		case strings.Contains(lower, "fatal") || strings.Contains(lower, "exiting"):
			return fmt.Errorf("openvpn: %s", line)
		}
	}
	return nil
}

func lastLogLine() string {
	lines := readLogLines()
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		return line
	}
	return ""
}

func readLogLines() []string {
	stateMu.Lock()
	logPath := currentLogPath
	stateMu.Unlock()
	if logPath == "" {
		return nil
	}
	return readTailLines(logPath, maxLogTailBytes)
}

func readTailLines(path string, maxBytes int64) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil
	}
	truncated := info.Size() > maxBytes
	if truncated {
		if _, err := f.Seek(-maxBytes, io.SeekEnd); err != nil {
			return nil
		}
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes))
	if err != nil {
		return nil
	}
	clean := strings.ReplaceAll(string(data), "\x00", "\n")
	if truncated {
		if idx := strings.IndexByte(clean, '\n'); idx >= 0 {
			clean = clean[idx+1:]
		}
	}
	return strings.Split(clean, "\n")
}

func extractCipher(ovpnConfig []byte) string {
	lines := strings.Split(string(ovpnConfig), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.EqualFold(fields[0], "cipher") {
			return fields[1]
		}
	}
	return ""
}

func sanitizeConfig(raw []byte) []byte {
	lines := strings.Split(string(raw), "\n")
	out := make([]string, 0, len(lines))
	skipKeys := map[string]struct{}{
		"log":            {},
		"log-append":     {},
		"status":         {},
		"daemon":         {},
		"writepid":       {},
		"verb":           {},
		"persist-key":    {},
		"syslog":         {},
		"management":     {},
		"auth-user-pass": {},
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
			out = append(out, line)
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) == 0 {
			continue
		}
		if _, skip := skipKeys[strings.ToLower(fields[0])]; skip {
			continue
		}
		out = append(out, line)
	}
	return []byte(strings.Join(out, "\n"))
}
