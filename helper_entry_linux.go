//go:build linux

package main

import (
	"os"

	"github.com/shigure-ruiseki/umajpvpn/internal/connect"
)

// runHelperMode dispatches the persistent elevated OpenVPN helper before Wails starts.
func runHelperMode() {
	if len(os.Args) >= 2 && os.Args[1] == "--linux-helper" {
		os.Exit(connect.RunLinuxHelper())
	}
}
