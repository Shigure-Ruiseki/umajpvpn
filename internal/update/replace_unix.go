//go:build !windows

package update

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

func scheduleUnixReplace(target, source string) error {
	const script = `while kill -0 "$1" 2>/dev/null; do sleep 0.2; done
mv -f "$2" "$3" || exit 1
"$3" >/dev/null 2>&1 </dev/null &
`
	cmd := exec.Command("sh", "-c", script, "umajpvpn-updater", strconv.Itoa(os.Getpid()), source, target)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start update helper: %w", err)
	}
	if err := cmd.Process.Release(); err != nil {
		return fmt.Errorf("release update helper: %w", err)
	}
	return nil
}
