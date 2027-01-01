//go:build darwin

package connect

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
)

// PrepareGameAPIHosts resolves the game API and updates its managed /etc/hosts block.
func PrepareGameAPIHosts() error { return ensureGameAPIHosts() }

func ensureGameAPIHosts() error {
	ips, err := resolveIPv4WithNSLookup(gameAPIHostname)
	if err != nil {
		return fmt.Errorf("resolve %s with nslookup: %w", gameAPIHostname, err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("nslookup returned no IPv4 addresses for %s", gameAPIHostname)
	}

	const hostsPath = "/etc/hosts"
	original, err := os.ReadFile(hostsPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", hostsPath, err)
	}
	updated, err := replaceManagedHostsBlock(original, ips)
	if err != nil {
		return fmt.Errorf("update managed entries in %s: %w", hostsPath, err)
	}
	if bytes.Equal(original, updated) {
		return nil
	}

	tmp, err := os.CreateTemp("", "umajpvpn-hosts-*")
	if err != nil {
		return fmt.Errorf("create temporary hosts file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := tmp.Chmod(0644); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(updated); err != nil {
		tmp.Close()
		return fmt.Errorf("write temporary hosts file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temporary hosts file: %w", err)
	}

	if os.Geteuid() == 0 {
		if output, err := exec.Command("/usr/bin/install", "-m", "0644", tmpPath, hostsPath).CombinedOutput(); err != nil {
			return fmt.Errorf("update %s: %w: %s", hostsPath, err, strings.TrimSpace(string(output)))
		}
		return nil
	}
	command := "/usr/bin/install -m 0644 " + shellQuote(tmpPath) + " " + shellQuote(hostsPath)
	appleScript := "do shell script " + fmt.Sprintf("%q", command) + " with administrator privileges"
	output, err := exec.Command("/usr/bin/osascript", "-e", appleScript).CombinedOutput()
	if err != nil {
		return fmt.Errorf("administrator-authorized update of %s failed: %w: %s", hostsPath, err, strings.TrimSpace(string(output)))
	}
	return nil
}

func resolveIPv4WithNSLookup(hostname string) ([]net.IP, error) {
	output, err := exec.Command("/usr/bin/nslookup", hostname).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}
	var ips []net.IP
	seen := make(map[string]struct{})
	inAnswer := false
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "name:") {
			inAnswer = true
			continue
		}
		if !inAnswer || !strings.HasPrefix(lower, "address:") {
			continue
		}
		value := strings.TrimSpace(line[len("Address:"):])
		if host, _, ok := strings.Cut(value, "#"); ok {
			value = host
		}
		ip := net.ParseIP(value)
		if ip == nil || ip.To4() == nil {
			continue
		}
		key := ip.To4().String()
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		ips = append(ips, ip.To4())
	}
	return ips, nil
}

func replaceManagedHostsBlock(original []byte, ips []net.IP) ([]byte, error) {
	lines := strings.Split(strings.TrimRight(string(original), "\n"), "\n")
	kept := make([]string, 0, len(lines)+len(ips)+2)
	inBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch trimmed {
		case hostsBeginMarker:
			if inBlock {
				return nil, fmt.Errorf("nested managed block marker")
			}
			inBlock = true
		case hostsEndMarker:
			if !inBlock {
				return nil, fmt.Errorf("managed block end marker without a start marker")
			}
			inBlock = false
		default:
			if !inBlock {
				kept = append(kept, line)
			}
		}
	}
	if inBlock {
		return nil, fmt.Errorf("managed block start marker without an end marker")
	}
	for len(kept) > 0 && kept[len(kept)-1] == "" {
		kept = kept[:len(kept)-1]
	}
	kept = append(kept, hostsBeginMarker)
	for _, ip := range ips {
		kept = append(kept, fmt.Sprintf("%s\t%s", ip.String(), gameAPIHostname))
	}
	kept = append(kept, hostsEndMarker)
	return []byte(strings.Join(kept, "\n") + "\n"), nil
}
