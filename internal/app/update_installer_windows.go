//go:build windows

package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func isPackageManagedInstall() (bool, error) {
	executable, err := os.Executable()
	if err != nil {
		return false, err
	}
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return false, nil
	}
	installRoot := filepath.Join(localAppData, "UmaJPVPN")
	rel, err := filepath.Rel(installRoot, executable)
	if err != nil {
		return false, nil
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel), nil
}

func packageAssetName(tag string) string {
	return fmt.Sprintf("umajpvpn-%s-windows-%s.msi", tag, goArchitecture())
}

func installSystemPackage(packagePath string) error {
	// The UmaJPVPN MSI is per-user (LocalAppData), so it does not require UAC.
	cmd := exec.Command("msiexec.exe", "/i", packagePath, "/passive", "/norestart")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err := cmd.Run()
	if err == nil {
		return nil
	}
	if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 3010 {
		return nil
	}
	return fmt.Errorf("Windows Installer failed: %w", err)
}
