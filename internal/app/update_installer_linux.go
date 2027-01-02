//go:build linux

package app

import (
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

// managedInstallFormat returns an explicit script format only when a native
// package database owns the running executable. Otherwise Wails handles updates.
func managedInstallFormat() (string, error) {
	manager, err := currentLinuxPackageManager()
	if err != nil {
		return "", err
	}
	switch manager {
	case linuxAPT:
		return "deb", nil
	case linuxRPM:
		return "rpm", nil
	case linuxPacman:
		return "archlinux", nil
	default:
		return "", nil
	}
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

func scriptPlatform() string { return "linux" }
