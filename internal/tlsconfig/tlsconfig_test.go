// SPDX-License-Identifier:Apache-2.0

package tlsconfig

import (
	"crypto/tls"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	certutil "k8s.io/client-go/util/cert"
)

func TestSuppliedCertificateKeepsSIGTERM(t *testing.T) {
	if dir := os.Getenv("TLSCONFIG_TEST_DIR"); dir != "" {
		if _, err := For(func(*tls.Config) {}, filepath.Join(dir, "tls.crt"), filepath.Join(dir, "tls.key")); err != nil {
			t.Fatal(err)
		}
		_ = syscall.Kill(os.Getpid(), syscall.SIGTERM)
		time.Sleep(time.Second) // Finishes only if SIGTERM was swallowed.
		return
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

	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	cmd.Env = append(os.Environ(), "TLSCONFIG_TEST_DIR="+dir)
	out, _ := cmd.CombinedOutput()
	if status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); !ok || status.Signal() != syscall.SIGTERM {
		t.Fatalf("process was not terminated by SIGTERM: %v\n%s", cmd.ProcessState, out)
	}
}
