//go:build !linux && !darwin && !windows

package app

func isPackageManagedInstall() (bool, error) { return false, nil }
func packageAssetName(string) string         { return "" }
func installSystemPackage(string) error      { return nil }
