//go:build linux

package connect

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

type linuxHelperReq struct {
	Action   string   `json:"action"`
	Args     []string `json:"args,omitempty"`
	LogPath  string   `json:"logPath,omitempty"`
	HostsTmp string   `json:"hostsTmp,omitempty"`
}

type linuxHelperResp struct {
	OK    bool   `json:"ok"`
	PID   int    `json:"pid,omitempty"`
	Error string `json:"error,omitempty"`
}

type runningHelperCmd struct {
	cmd  *exec.Cmd
	done chan struct{}
}

var (
	helperMu     sync.Mutex
	helperCmd    *exec.Cmd
	helperStdin  io.WriteCloser
	helperStdout *bufio.Reader
)

func validateHostsTmpPath(path string) error {
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return errors.New("invalid hostsTmp path")
	}
	if !strings.HasPrefix(filepath.Base(path), "umajpvpn-hosts-") {
		return errors.New("hostsTmp must be an umajpvpn-hosts-* file")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("stat hostsTmp: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("hostsTmp must be a regular file")
	}
	return nil
}

func validateLogPath(path string) error {
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return errors.New("invalid logPath")
	}
	if filepath.Base(path) != "openvpn.log" || !strings.HasPrefix(filepath.Base(filepath.Dir(path)), "umajpvpn-") {
		return errors.New("logPath must be openvpn.log inside an umajpvpn-* directory")
	}
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return errors.New("logPath must be a regular file")
	} else if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("stat logPath: %w", err)
	}
	return nil
}

func cleanupOrphanOpenVPN() {
	_ = exec.Command("pkill", "-TERM", "-f", "openvpn.*umajpvpn-").Run()
	for i := 0; i < 20; i++ {
		if err := exec.Command("pgrep", "-f", "openvpn.*umajpvpn-").Run(); err != nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = exec.Command("pkill", "-KILL", "-f", "openvpn.*umajpvpn-").Run()
}

// RunLinuxHelper runs as a persistent elevated child process started once via pkexec.
// It receives newline-delimited JSON commands on stdin and responds on stdout.
// When stdin reaches EOF (app exit or crash), it stops OpenVPN and exits.
func RunLinuxHelper() int {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	enc := json.NewEncoder(os.Stdout)

	var active *runningHelperCmd
	var activeMu sync.Mutex
	orphansCleaned := false

	stopActive := func(checkOrphans bool) {
		activeMu.Lock()
		running := active
		active = nil
		activeMu.Unlock()

		if running != nil && running.cmd != nil && running.cmd.Process != nil {
			_ = running.cmd.Process.Signal(syscall.SIGTERM)
			select {
			case <-running.done:
			case <-time.After(2 * time.Second):
				_ = running.cmd.Process.Kill()
				<-running.done
			}
			return
		}
		if checkOrphans {
			cleanupOrphanOpenVPN()
		}
	}

	defer stopActive(true)

	for scanner.Scan() {
		var req linuxHelperReq
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			_ = enc.Encode(linuxHelperResp{OK: false, Error: "invalid request"})
			continue
		}

		switch req.Action {
		case "ping":
			_ = enc.Encode(linuxHelperResp{OK: true})

		case "hosts":
			if err := validateHostsTmpPath(req.HostsTmp); err != nil {
				_ = enc.Encode(linuxHelperResp{OK: false, Error: err.Error()})
				continue
			}
			if out, err := exec.Command("install", "-m", "0644", req.HostsTmp, "/etc/hosts").CombinedOutput(); err != nil {
				_ = enc.Encode(linuxHelperResp{OK: false, Error: fmt.Sprintf("install hosts: %v: %s", err, strings.TrimSpace(string(out)))})
				continue
			}
			_ = os.Remove(req.HostsTmp)
			_ = enc.Encode(linuxHelperResp{OK: true})

		case "start":
			stopActive(!orphansCleaned)
			orphansCleaned = true

			if err := validateLogPath(req.LogPath); err != nil {
				_ = enc.Encode(linuxHelperResp{OK: false, Error: err.Error()})
				continue
			}
			if req.HostsTmp != "" {
				if err := validateHostsTmpPath(req.HostsTmp); err != nil {
					_ = enc.Encode(linuxHelperResp{OK: false, Error: err.Error()})
					continue
				}
				if out, err := exec.Command("install", "-m", "0644", req.HostsTmp, "/etc/hosts").CombinedOutput(); err != nil {
					_ = enc.Encode(linuxHelperResp{OK: false, Error: fmt.Sprintf("install hosts: %v: %s", err, strings.TrimSpace(string(out)))})
					continue
				}
				_ = os.Remove(req.HostsTmp)
			}

			logFile, err := os.OpenFile(req.LogPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
			if err != nil {
				_ = enc.Encode(linuxHelperResp{OK: false, Error: fmt.Sprintf("open log: %v", err)})
				continue
			}

			cmd := exec.Command("openvpn", req.Args...)
			cmd.Stdout = logFile
			cmd.Stderr = logFile
			if err := cmd.Start(); err != nil {
				_ = logFile.Close()
				_ = enc.Encode(linuxHelperResp{OK: false, Error: fmt.Sprintf("start openvpn: %v", err)})
				continue
			}
			_ = logFile.Close()

			done := make(chan struct{})
			go func() {
				_ = cmd.Wait()
				close(done)
			}()

			activeMu.Lock()
			active = &runningHelperCmd{cmd: cmd, done: done}
			activeMu.Unlock()

			_ = enc.Encode(linuxHelperResp{OK: true, PID: cmd.Process.Pid})

		case "stop":
			stopActive(false)
			_ = enc.Encode(linuxHelperResp{OK: true})

		case "shutdown":
			stopActive(false)
			_ = enc.Encode(linuxHelperResp{OK: true})
			return 0

		default:
			_ = enc.Encode(linuxHelperResp{OK: false, Error: "unknown action"})
		}
	}

	return 0
}

// InitElevation starts the persistent elevated helper once on Linux so the user
// is only prompted for privileges a single time per app session.
func InitElevation() error {
	if os.Getuid() == 0 {
		return nil
	}
	return ensureLinuxHelperLockedWrapper()
}

func ensureLinuxHelperLockedWrapper() error {
	helperMu.Lock()
	defer helperMu.Unlock()
	return ensureLinuxHelperLocked()
}

func ensureLinuxHelperLocked() error {
	if helperCmd != nil && helperCmd.Process != nil && helperStdin != nil && helperStdout != nil {
		return nil
	}

	if _, err := exec.LookPath("pkexec"); err != nil {
		return fmt.Errorf("Polkit pkexec is required to authorize VPN system networking privileges")
	}

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}

	cmd := exec.Command("pkexec", exe, "--linux-helper")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("open helper stdin: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return fmt.Errorf("open helper stdout: %w", err)
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		return fmt.Errorf("start elevated helper: %w", err)
	}

	helperCmd = cmd
	helperStdin = stdin
	helperStdout = bufio.NewReader(stdout)

	resp, err := roundTripHelperLocked(linuxHelperReq{Action: "ping"})
	if err != nil || !resp.OK {
		cleanupHelperLocked()
		if err != nil {
			return fmt.Errorf("authorize elevated helper: %w", err)
		}
		return fmt.Errorf("authorize elevated helper: %s", resp.Error)
	}
	return nil
}

func roundTripHelperLocked(req linuxHelperReq) (linuxHelperResp, error) {
	if helperStdin == nil || helperStdout == nil {
		return linuxHelperResp{}, errors.New("helper is not running")
	}
	data, err := json.Marshal(req)
	if err != nil {
		return linuxHelperResp{}, err
	}
	if _, err := helperStdin.Write(append(data, '\n')); err != nil {
		return linuxHelperResp{}, err
	}
	line, err := helperStdout.ReadBytes('\n')
	if err != nil {
		return linuxHelperResp{}, err
	}
	var resp linuxHelperResp
	if err := json.Unmarshal(line, &resp); err != nil {
		return linuxHelperResp{}, err
	}
	return resp, nil
}

func cleanupHelperLocked() {
	if helperStdin != nil {
		_ = helperStdin.Close()
		helperStdin = nil
	}
	helperStdout = nil
	if helperCmd != nil {
		_ = helperCmd.Wait()
		helperCmd = nil
	}
}

func sendLinuxHelper(req linuxHelperReq) (linuxHelperResp, error) {
	helperMu.Lock()
	defer helperMu.Unlock()

	if err := ensureLinuxHelperLocked(); err != nil {
		return linuxHelperResp{}, err
	}
	resp, err := roundTripHelperLocked(req)
	if err != nil {
		cleanupHelperLocked()
		if err2 := ensureLinuxHelperLocked(); err2 != nil {
			return linuxHelperResp{}, err
		}
		resp, err = roundTripHelperLocked(req)
		if err != nil {
			cleanupHelperLocked()
			return linuxHelperResp{}, err
		}
	}
	return resp, nil
}

func helperStartOpenVPN(args []string, logPath string, hostsTmp string) (int, error) {
	resp, err := sendLinuxHelper(linuxHelperReq{
		Action:   "start",
		Args:     args,
		LogPath:  logPath,
		HostsTmp: hostsTmp,
	})
	if err != nil {
		return 0, err
	}
	if !resp.OK {
		return 0, errors.New(resp.Error)
	}
	return resp.PID, nil
}

func helperStopOpenVPN() error {
	helperMu.Lock()
	defer helperMu.Unlock()
	if helperCmd == nil || helperStdin == nil {
		return nil
	}
	_, err := roundTripHelperLocked(linuxHelperReq{Action: "stop"})
	return err
}

func helperInstallHosts(tmpPath string) error {
	resp, err := sendLinuxHelper(linuxHelperReq{
		Action:   "hosts",
		HostsTmp: tmpPath,
	})
	if err != nil {
		return err
	}
	if !resp.OK {
		return errors.New(resp.Error)
	}
	return nil
}

// ShutdownHelper gracefully stops the persistent elevated helper when the app exits.
func ShutdownHelper() {
	helperMu.Lock()
	defer helperMu.Unlock()
	if helperCmd == nil || helperStdin == nil {
		return
	}
	_, _ = roundTripHelperLocked(linuxHelperReq{Action: "shutdown"})
	cleanupHelperLocked()
}
