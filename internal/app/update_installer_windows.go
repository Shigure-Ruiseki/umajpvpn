//go:build windows

package app

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

func managedInstallFormat() (string, error) {
	root, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall`, registry.READ)
	if err != nil {
		if err == registry.ErrNotExist {
			return "", nil
		}
		return "", err
	}
	defer root.Close()
	keys, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return "", err
	}
	for _, name := range keys {
		key, err := registry.OpenKey(root, name, registry.READ)
		if err != nil {
			continue
		}
		displayName, _, valueErr := key.GetStringValue("DisplayName")
		key.Close()
		if valueErr == nil && strings.EqualFold(displayName, "UmaJPVPN") {
			return "windows", nil
		}
	}
	return "", nil
}

func scriptPlatform() string { return "windows" }
