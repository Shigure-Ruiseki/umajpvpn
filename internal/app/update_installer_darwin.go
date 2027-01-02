//go:build darwin

package app

import "os/exec"

func managedInstallFormat() (string, error) {
	if exec.Command("/usr/sbin/pkgutil", "--pkg-info", "com.shigure.umajpvpn").Run() == nil {
		return "macos", nil
	}
	return "", nil
}

func scriptPlatform() string { return "darwin" }
