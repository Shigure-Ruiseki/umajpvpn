//go:build !windows

package updater

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"time"
)

func scheduleUnixReplace(target, source string) error {
	// Wait for the current process to exit before replacing it. This also works
	// on platforms that do not permit renaming an executing binary.
	const script = `while kill -0 "$1" 2>/dev/null; do sleep 0.2; done
mv -f -- "$2" "$3" || exit 1
"$3" >/dev/null 2>&1 </dev/null &
`
	cmd := exec.Command("sh", "-c", script, "umajpvpn-updater", strconv.Itoa(os.Getpid()), source, target)
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start update helper: %w", err)
	}
	if err := cmd.Process.Release(); err != nil {
		return fmt.Errorf("release update helper: %w", err)
	}
	time.Sleep(100 * time.Millisecond)
	return nil
}
