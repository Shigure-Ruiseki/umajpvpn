//go:build unix

package connect

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const hostsFilePath = "/etc/hosts"

func prepareGameAPIHostsFile() (string, bool, error) {
	ips, err := resolveIPv4WithNSLookup(gameAPIHostname)
	if err != nil {
		return "", false, fmt.Errorf("resolve %s with nslookup: %w", gameAPIHostname, err)
	}
	if len(ips) == 0 {
		return "", false, fmt.Errorf("nslookup returned no IPv4 addresses for %s", gameAPIHostname)
	}

	original, err := os.ReadFile(hostsFilePath)
	if err != nil {
		return "", false, fmt.Errorf("read %s: %w", hostsFilePath, err)
	}

	updated, err := replaceManagedHostsBlock(original, ips)
	if err != nil {
		return "", false, fmt.Errorf("update managed entries in %s: %w", hostsFilePath, err)
	}
	if bytes.Equal(original, updated) {
		return "", false, nil
	}

	tmp, err := os.CreateTemp("", "umajpvpn-hosts-*")
	if err != nil {
		return "", false, fmt.Errorf("create temporary hosts file: %w", err)
	}
	tmpPath := tmp.Name()
	if err := tmp.Chmod(0644); err != nil {
		tmp.Close()
		_ = os.Remove(tmpPath)
		return "", false, err
	}
	if _, err := tmp.Write(updated); err != nil {
		tmp.Close()
		_ = os.Remove(tmpPath)
		return "", false, fmt.Errorf("write temporary hosts file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", false, fmt.Errorf("close temporary hosts file: %w", err)
	}
	return tmpPath, true, nil
}

func resolveIPv4WithNSLookup(hostname string) ([]net.IP, error) {
	nslookupBin := "nslookup"
	if runtime.GOOS == "darwin" {
		nslookupBin = "/usr/bin/nslookup"
	}
	output, err := exec.Command(nslookupBin, hostname).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}

	var ips []net.IP
	seen := make(map[string]struct{})
	inAnswer := false
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		lower := strings.ToLower(line)

		if strings.HasPrefix(lower, "name:") {
			inAnswer = true
			continue
		}
		if !inAnswer || !strings.HasPrefix(lower, "address:") {
			continue
		}

		value := strings.TrimSpace(line[len("Address:"):])
		// Some nslookup implementations append a DNS port suffix.
		if host, _, ok := strings.Cut(value, "#"); ok {
			value = host
		}
		ip := net.ParseIP(value)
		if ip == nil || ip.To4() == nil {
			continue
		}
		key := ip.To4().String()
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		ips = append(ips, ip.To4())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return ips, nil
}

func replaceManagedHostsBlock(original []byte, ips []net.IP) ([]byte, error) {
	lines := strings.Split(strings.TrimRight(string(original), "\n"), "\n")
	kept := make([]string, 0, len(lines)+len(ips)+2)
	inManagedBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == hostsBeginMarker {
			if inManagedBlock {
				return nil, fmt.Errorf("nested managed block marker")
			}
			inManagedBlock = true
			continue
		}
		if trimmed == hostsEndMarker {
			if !inManagedBlock {
				return nil, fmt.Errorf("managed block end marker without a start marker")
			}
			inManagedBlock = false
			continue
		}
		if !inManagedBlock {
			kept = append(kept, line)
		}
	}

	if inManagedBlock {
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
