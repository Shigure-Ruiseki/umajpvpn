//go:build unix && !darwin

package connect

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// PrepareGameAPIHosts resolves the game API and synchronizes its IPv4 addresses
// into a managed block in /etc/hosts. Call this during application startup and
// before connecting so the hostname remains resolvable before tunnel setup.
func PrepareGameAPIHosts() error {
	return ensureGameAPIHosts()
}

func ensureGameAPIHosts() error {
	tmpPath, needsUpdate, err := prepareGameAPIHostsFile()
	if err != nil || !needsUpdate {
		return err
	}
	defer os.Remove(tmpPath)

	if runtime.GOOS == "linux" && os.Getuid() != 0 {
		if err := helperInstallHosts(tmpPath); err != nil {
			return fmt.Errorf("update %s: %w", hostsFilePath, err)
		}
		return nil
	}

	var cmd *exec.Cmd
	if os.Getuid() == 0 {
		cmd = exec.Command("install", "-m", "0644", tmpPath, hostsFilePath)
	} else {
		cmd = exec.Command("sudo", "install", "-m", "0644", tmpPath, hostsFilePath)
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("update %s: %w: %s", hostsFilePath, err, strings.TrimSpace(string(output)))
	}
	return nil
}
