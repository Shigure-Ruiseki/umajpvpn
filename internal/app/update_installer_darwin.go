//go:build darwin

package app

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func isPackageManagedInstall() (bool, error) {
	err := exec.Command("/usr/sbin/pkgutil", "--pkg-info", "com.shigure.umajpvpn").Run()
	return err == nil, nil
}

func packageAssetName(tag string) string {
	return fmt.Sprintf("umajpvpn-%s-macos-%s.pkg", tag, goArchitecture())
}

func installSystemPackage(packagePath string) error {
	if _, err := exec.LookPath("osascript"); err != nil {
		return errors.New("osascript is required to request administrator authorization")
	}
	path := filepath.Clean(packagePath)
	if strings.ContainsAny(path, "\n\r") {
		return errors.New("unsafe temporary package path")
	}
	quotedPath := "'" + strings.ReplaceAll(path, "'", "'\\''") + "'"
	script := "do shell script " + strconv.Quote("/usr/sbin/installer -pkg "+quotedPath+" -target /") + " with administrator privileges"
	cmd := exec.Command("/usr/bin/osascript", "-e", script)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("administrator-authorized macOS package installation failed: %w", err)
	}
	return nil
}
