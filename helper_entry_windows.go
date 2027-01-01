//go:build windows

package main

import (
	"os"
	"strconv"

	"github.com/shigure-ruiseki/umajpvpn/internal/connect"
)

// runHelperMode dispatches the elevated OpenVPN helper before Wails starts.
func runHelperMode() {
	if len(os.Args) < 2 || os.Args[1] != "--helper" {
		return
	}
	if len(os.Args) != 4 {
		os.Exit(2)
	}

	parentPID, err := strconv.Atoi(os.Args[3])
	if err != nil || parentPID <= 0 {
		os.Exit(2)
	}
	os.Exit(connect.RunHelper(os.Args[2], parentPID))
}
