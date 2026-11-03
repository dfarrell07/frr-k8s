//go:build unix

// SPDX-License-Identifier:Apache-2.0

package tlsconfig

import (
	"crypto/tls"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	certutil "k8s.io/client-go/util/cert"
)

// Watching certificates must not change how the exporter handles SIGTERM.
func TestCertificateWatcherKeepsDefaultSIGTERM(t *testing.T) {
	if dir := os.Getenv("FRR_TLS_SIGNAL_TEST_DIR"); dir != "" {
		_, err := For(func(*tls.Config) {}, filepath.Join(dir, "tls.crt"), filepath.Join(dir, "tls.key"))
		if err != nil {
			t.Fatal(err)
		}
		if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Second)
		return // A swallowed SIGTERM lets the subprocess exit successfully.
	}

	dir := t.TempDir()
	cert, key, err := certutil.GenerateSelfSignedCertKey("test", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"tls.crt": cert, "tls.key": key} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestCertificateWatcherKeepsDefaultSIGTERM$")
	cmd.Env = append(os.Environ(), "FRR_TLS_SIGNAL_TEST_DIR="+dir)
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected SIGTERM termination, got %v; subprocess output:\n%s", err, out)
	}
	status, ok := exitErr.Sys().(syscall.WaitStatus)
	if !ok || status.Signal() != syscall.SIGTERM {
		t.Fatalf("expected SIGTERM termination, got %v; subprocess output:\n%s", exitErr, out)
	}
}
