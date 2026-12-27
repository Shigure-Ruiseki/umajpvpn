//go:build windows

package updater

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

func scheduleWindowsReplace(target, source string) error {
	script := `param([int]$ParentPid, [string]$Source, [string]$Target)
try {
  Wait-Process -Id $ParentPid -ErrorAction Stop
} catch {}
Move-Item -LiteralPath $Source -Destination $Target -Force
Start-Process -FilePath $Target
`
	scriptFile, err := os.CreateTemp(filepath.Dir(target), "umajpvpn-update-*.ps1")
	if err != nil {
		return fmt.Errorf("create update helper: %w", err)
	}
	scriptPath := scriptFile.Name()
	defer os.Remove(scriptPath)
	if _, err := scriptFile.WriteString(script); err != nil {
		scriptFile.Close()
		return err
	}
	if err := scriptFile.Close(); err != nil {
		return err
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-WindowStyle", "Hidden", "-ExecutionPolicy", "Bypass",
		"-File", scriptPath, "-ParentPid", strconv.Itoa(os.Getpid()), "-Source", source, "-Target", target)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start Windows update helper: %w", err)
	}
	if err := cmd.Process.Release(); err != nil {
		return fmt.Errorf("release Windows update helper: %w", err)
	}
	return nil
}
