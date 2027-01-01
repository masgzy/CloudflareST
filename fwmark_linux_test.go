//go:build linux && !android

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestFwmarkStartupPermissionFailure(t *testing.T) {
	const helper = "CFST_TEST_FWMARK_STARTUP"
	if os.Getenv(helper) == "1" {
		os.Args = []string{"cfst", "--fwmark=1", "--ip=127.0.0.1", "--no-download", "--color=never", "--output=" + os.Getenv("CFST_TEST_FWMARK_OUTPUT")}
		os.Exit(run())
	}
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, syscall.IPPROTO_TCP)
	if err != nil {
		t.Skipf("cannot check local socket permissions: %v", err)
	}
	err = syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_MARK, 1)
	syscall.Close(fd)
	if !errors.Is(err, syscall.EPERM) && !errors.Is(err, syscall.EACCES) {
		t.Skipf("requires a host that denies SO_MARK, got %v", err)
	}
	output := filepath.Join(t.TempDir(), "result.csv")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFwmarkStartupPermissionFailure$")
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), helper+"=1", "CFST_TEST_FWMARK_OUTPUT="+output)
	b, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("expected startup exit 1, got %v: %s", err, b)
	}
	s := string(b)
	if !strings.Contains(s, "SO_MARK") || !strings.Contains(s, "CAP_NET_ADMIN") || !strings.Contains(s, "CAP_NET_RAW") {
		t.Fatalf("missing actionable configuration error: %s", s)
	}
	if strings.Contains(s, "开始延迟测速") {
		t.Fatalf("must stop before starting measurement: %s", s)
	}
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("must not create or replace CSV on startup failure: %v", err)
	}
}
