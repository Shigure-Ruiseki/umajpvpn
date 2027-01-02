//go:build linux

package app

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

type linuxPackageManager string

const (
	linuxAPT    linuxPackageManager = "apt"
	linuxRPM    linuxPackageManager = "rpm"
	linuxPacman linuxPackageManager = "pacman"
)

var (
	linuxPMOnce sync.Once
	linuxPM     linuxPackageManager
	linuxPMErr  error
)

func currentLinuxPackageManager() (linuxPackageManager, error) {
	linuxPMOnce.Do(func() {
		executable, err := os.Executable()
		if err != nil {
			linuxPMErr = err
			return
		}
		_, linuxPM = detectLinuxPackageManager(executable)
	})
	return linuxPM, linuxPMErr
}

func isPackageManagedInstall() (bool, error) {
	manager, err := currentLinuxPackageManager()
	if err != nil {
		return false, err
	}
	return manager != "", nil
}

func packageAssetName(tag string) string {
	manager, err := currentLinuxPackageManager()
	if err != nil {
		return ""
	}
	return linuxPackageAssetName(tag, goArchitecture(), manager)
}

func linuxPackageAssetName(tag, arch string, manager linuxPackageManager) string {
	extension := ""
	switch manager {
	case linuxAPT:
		extension = "deb"
	case linuxRPM:
		extension = "rpm"
	case linuxPacman:
		extension = "pkg.tar.zst"
	default:
		return ""
	}
	return fmt.Sprintf("umajpvpn-%s-linux-%s.%s", tag, arch, extension)
}

func installSystemPackage(packagePath string) error {
	if _, err := exec.LookPath("pkexec"); err != nil {
		return errors.New("Polkit pkexec is required to update a system-installed Linux package")
	}
	manager, err := currentLinuxPackageManager()
	if err != nil {
		return err
	}
	var command string
	var args []string
	switch manager {
	case linuxAPT:
		command, args = "apt-get", []string{"install", "-y", packagePath}
	case linuxRPM:
		switch {
		case commandExists("dnf"):
			command, args = "dnf", []string{"install", "-y", packagePath}
		case commandExists("zypper"):
			command, args = "zypper", []string{"--non-interactive", "install", packagePath}
		case commandExists("yum"):
			command, args = "yum", []string{"localinstall", "-y", packagePath}
		default:
			return errors.New("no supported RPM package manager (dnf, zypper, or yum) was found")
		}
	case linuxPacman:
		command, args = "pacman", []string{"-U", "--noconfirm", packagePath}
	default:
		return errors.New("could not identify the package manager that owns UmaJPVPN")
	}
	binary, err := exec.LookPath(command)
	if err != nil {
		return fmt.Errorf("%s is not available: %w", command, err)
	}
	cmd := exec.Command("pkexec", append([]string{binary}, args...)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Polkit-authorized %s installation failed: %w", command, err)
	}
	return nil
}

func detectLinuxPackageManager(executable string) (string, linuxPackageManager) {
	resolved, err := filepath.EvalSymlinks(executable)
	if err == nil {
		executable = resolved
	}
	checks := []struct {
		binary  string
		args    []string
		manager linuxPackageManager
	}{
		{"dpkg-query", []string{"-S", executable}, linuxAPT},
		{"rpm", []string{"-qf", executable}, linuxRPM},
		{"pacman", []string{"-Qo", executable}, linuxPacman},
	}
	for _, check := range checks {
		if commandExists(check.binary) && exec.Command(check.binary, check.args...).Run() == nil {
			return executable, check.manager
		}
	}
	return executable, ""
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
