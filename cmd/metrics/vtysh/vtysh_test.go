// SPDX-License-Identifier:Apache-2.0

package vtysh

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func cliScript(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "vtysh")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunKeepsDiagnosticsOutOfJSON(t *testing.T) {
	path := cliScript(t, `printf '{"peers": []}\n'; printf 'warning\n' >&2`)
	out, err := run(t.Context(), path, "show bgp vrf all json")
	if err != nil || out != "{\"peers\": []}\n" {
		t.Fatalf("output %q, error %v", out, err)
	}
}

func TestRunReportsCommandFailure(t *testing.T) {
	for _, tt := range []struct {
		name, script, command, diagnostic string
		exitCode                          int
	}{
		{"stderr", `printf 'failed to read daemon\n' >&2; exit 7`, "show bfd vrf default peers json", "failed to read daemon", 7},
		{"stdout", `printf '%% Unknown command: show evpn vni json\n'; exit 1`, "show evpn vni json", "% Unknown command: show evpn vni json", 1},
		{"no output", `exit 1`, "show evpn vni json", "", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := cliScript(t, tt.script)
			_, err := run(t.Context(), path, tt.command)
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tt.exitCode {
				t.Fatalf("missing exit status %d: %v", tt.exitCode, err)
			}
			want := fmt.Sprintf("vtysh %q: exit status %d", tt.command, tt.exitCode)
			if tt.diagnostic != "" {
				want += ": " + tt.diagnostic
			}
			if err.Error() != want {
				t.Fatalf("error %q, want %q", err, want)
			}
		})
	}
}

func TestRunAppliesCommandDeadline(t *testing.T) {
	oldPath, oldTimeout := vtyshPath, commandTimeout
	t.Cleanup(func() {
		vtyshPath, commandTimeout = oldPath, oldTimeout
	})
	pidFile := filepath.Join(t.TempDir(), "pid")
	vtyshPath = cliScript(t, fmt.Sprintf("echo $$ > %q\nexec sleep 10", pidFile))
	commandTimeout = time.Second
	start := time.Now()
	_, err := Run("show bgp vrf all json")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline error, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("Run returned after %v, want shortly after the %v deadline", elapsed, commandTimeout)
	}
	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	var pid int
	if _, err := fmt.Sscan(string(data), &pid); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(pid, 0); err != syscall.ESRCH {
		t.Fatalf("command %d remains after cancellation: %v", pid, err)
	}
}
