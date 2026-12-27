//go:build windows

package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/shigure-ruiseki/umajpvpn/internal/connect"
	"github.com/shigure-ruiseki/umajpvpn/internal/update"
)

func main() {
	switch {
	case len(os.Args) == 4 && os.Args[1] == "--helper":
		parentPID, err := strconv.Atoi(os.Args[3])
		if err != nil {
			os.Exit(3)
		}
		os.Exit(connect.RunHelper(os.Args[2], parentPID))

	case len(os.Args) == 2 && os.Args[1] == "--version":
		fmt.Println(Version)
		return

	case len(os.Args) == 2 && os.Args[1] == "--console-diagnose":
		consoleDump()
		return
	}

	go update.CheckAndNotify(Version)

	if err := connect.PrepareGameAPIHosts(); err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot resolve %s: %v\n", connect.GameAPIHostname, err)
		os.Exit(1)
	}

	os.Exit(runTUI())
}
