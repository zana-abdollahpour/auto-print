package pkg

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func LoadPrinters(path string) ([]string, error) {
	prefixes, err := readPrefixes(path)
	if err != nil {
		return nil, err
	}
	if len(prefixes) == 0 {
		return nil, fmt.Errorf("no prefixes found in %s", path)
	}

	installed, err := getInstalledPrinters()
	if err != nil {
		return nil, err
	}

	var matched []string
	for _, printer := range installed {
		for _, prefix := range prefixes {
			if strings.HasPrefix(strings.ToLower(printer), strings.ToLower(prefix)) {
				matched = append(matched, printer)
				break
			}
		}
	}

	return matched, nil
}

func readPrefixes(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open prefixes file: %w", err)
	}
	defer f.Close()

	var prefixes []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			prefixes = append(prefixes, line)
		}
	}
	return prefixes, scanner.Err()
}

func getInstalledPrinters() ([]string, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive",
		"-Command", "Get-Printer | Select-Object -ExpandProperty Name")

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to query installed printers: %w", err)
	}

	var printers []string
	for line := range strings.SplitSeq(string(out), "\n") {
		name := strings.TrimSpace(line)
		if name != "" {
			printers = append(printers, name)
		}
	}
	return printers, nil
}
