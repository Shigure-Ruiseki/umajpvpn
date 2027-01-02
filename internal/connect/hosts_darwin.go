//go:build darwin

package connect

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// PrepareGameAPIHosts resolves the game API and updates its managed /etc/hosts block.
func PrepareGameAPIHosts() error { return ensureGameAPIHosts() }

func ensureGameAPIHosts() error {
	tmpPath, needsUpdate, err := prepareGameAPIHostsFile()
	if err != nil || !needsUpdate {
		return err
	}
	defer os.Remove(tmpPath)

	if os.Geteuid() == 0 {
		if output, err := exec.Command("/usr/bin/install", "-m", "0644", tmpPath, hostsFilePath).CombinedOutput(); err != nil {
			return fmt.Errorf("update %s: %w: %s", hostsFilePath, err, strings.TrimSpace(string(output)))
		}
		return nil
	}
	command := "/usr/bin/install -m 0644 " + shellQuote(tmpPath) + " " + shellQuote(hostsFilePath)
	appleScript := "do shell script " + strconv.Quote(command) + " with administrator privileges"
	output, err := exec.Command("/usr/bin/osascript", "-e", appleScript).CombinedOutput()
	if err != nil {
		return fmt.Errorf("administrator-authorized update of %s failed: %w: %s", hostsFilePath, err, strings.TrimSpace(string(output)))
	}
	return nil
}
