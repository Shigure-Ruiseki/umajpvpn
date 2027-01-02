//go:build !linux && !windows

package app

func managedInstallFormat() (string, error) { return "", nil }
func scriptPlatform() string                { return "" }
