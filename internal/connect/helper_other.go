//go:build !linux

package connect

// InitElevation is a no-op on non-Linux platforms.
func InitElevation() error { return nil }

// ShutdownHelper is a no-op on non-Linux platforms.
func ShutdownHelper() {}
