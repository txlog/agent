// Package host identifies the machine the agent runs on.
package host

// The original implementation of the os-release parser was derived from the
// osrelease package by Dániel Görbe (MIT licensed, 2021). Only the file format
// it reads remains: https://www.linux.org/docs/man5/os-release.html

import (
	"fmt"
	"os"
	"strings"
)

// Identity is how the server tells hosts apart.
type Identity struct {
	MachineID string
	Hostname  string
}

func Identify() (Identity, error) {
	data, err := os.ReadFile("/etc/machine-id")
	if err != nil {
		return Identity{}, fmt.Errorf("error while reading /etc/machine-id: %w", err)
	}
	hostname, err := os.Hostname()
	if err != nil {
		return Identity{}, fmt.Errorf("error while getting hostname: %w", err)
	}
	return Identity{MachineID: strings.TrimSpace(string(data)), Hostname: hostname}, nil
}

// OSRelease returns the fields of /etc/os-release.
func OSRelease() (map[string]string, error) {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return nil, err
	}
	return parseOSRelease(string(data)), nil
}

func parseOSRelease(data string) map[string]string {
	fields := make(map[string]string)
	for line := range strings.SplitSeq(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if key, value, found := strings.Cut(line, "="); found {
			fields[key] = strings.Trim(value, `"'`)
		}
	}
	return fields
}
