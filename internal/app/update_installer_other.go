//go:build !linux && !darwin && !windows

package app

func managedInstallFormat() (string, error) { return "", nil }
func scriptPlatform() string                { return "" }
