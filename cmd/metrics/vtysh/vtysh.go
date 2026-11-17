// SPDX-License-Identifier:Apache-2.0

package vtysh

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"github.com/metallb/frr-k8s/internal/frr"
)

type Cli func(args string) (string, error)

func Run(args string) (string, error) {
	return run("/usr/bin/vtysh", args)
}

func run(path, command string) (string, error) {
	cmd := exec.Command(path, "-c", command) //#nosec G204 -- args are hardcoded vtysh commands from within this package
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return string(out), fmt.Errorf("vtysh %q: %w%s", command, err, errorOrOutput(stderr.String(), string(out)))
	}
	return string(out), nil
}

// errorOrOutput returns ": " and the trimmed stderr, or stdout when stderr is
// empty, since vtysh prints errors such as "% Unknown command" to stdout.
func errorOrOutput(stderr, stdout string) string {
	if msg := strings.TrimSpace(stderr); msg != "" {
		return ": " + limitString(msg)
	}
	if msg := strings.TrimSpace(stdout); msg != "" {
		return ": " + limitString(msg)
	}
	return ""
}

func limitString(s string) string {
	const limit = 256
	if len(s) > limit {
		return s[:limit] + "..."
	}
	return s
}

var _ Cli = Run

func VRFs(frrCli Cli) ([]string, error) {
	vrfs, err := frrCli("show bgp vrf all json")
	if err != nil {
		return nil, err
	}
	parsedVRFs, err := frr.ParseVRFs(vrfs)
	if err != nil {
		return nil, err
	}
	return parsedVRFs, nil
}
