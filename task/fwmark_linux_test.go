//go:build linux && !android

package task

import (
	"errors"
	"strings"
	"syscall"
	"testing"
)

func TestValidateFwmarkProbe(t *testing.T) {
	for _, tc := range []struct {
		name string
		mark uint32
		err  error
	}{
		{"disabled", 0, syscall.EPERM},
		{"success", 0xffffffff, nil},
		{"permission", 1, syscall.EPERM},
		{"access", 1, syscall.EACCES},
		{"unsupported", 1, syscall.ENOPROTOOPT},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			err := validateFwmark(tc.mark, func(mark uint32) error {
				called = true
				if mark != tc.mark {
					t.Fatalf("probe mark = %#x, want %#x", mark, tc.mark)
				}
				return tc.err
			})
			if called != (tc.mark != 0) {
				t.Fatalf("probe called = %t for mark %#x", called, tc.mark)
			}
			if tc.mark == 0 || tc.err == nil {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if !errors.Is(err, tc.err) || !strings.Contains(err.Error(), "SO_MARK") {
				t.Fatalf("configuration error does not preserve cause/context: %v", err)
			}
			permission := errors.Is(tc.err, syscall.EPERM) || errors.Is(tc.err, syscall.EACCES)
			if permission && (!strings.Contains(err.Error(), "CAP_NET_ADMIN") || !strings.Contains(err.Error(), "CAP_NET_RAW")) {
				t.Fatalf("permission error lacks capability guidance: %v", err)
			}
		})
	}
}

type fwmarkRawConn struct {
	fd  uintptr
	err error
}

func (c fwmarkRawConn) Control(f func(uintptr)) error {
	if c.err != nil {
		return c.err
	}
	f(c.fd)
	return nil
}

func (fwmarkRawConn) Read(func(uintptr) bool) error  { panic("unexpected Read") }
func (fwmarkRawConn) Write(func(uintptr) bool) error { panic("unexpected Write") }

func TestFwmarkControlErrors(t *testing.T) {
	old := Fwmark
	t.Cleanup(func() { Fwmark = old })
	Fwmark = 0
	if setFwmarkControl() != nil {
		t.Fatal("zero mark must not install a socket callback")
	}
	if err := ValidateFwmark(); err != nil {
		t.Fatalf("disabled mark must not need socket permissions: %v", err)
	}
	Fwmark = 1
	control := setFwmarkControl()
	for _, want := range []error{syscall.EPERM, syscall.EACCES} {
		err := control("tcp4", "", fwmarkRawConn{err: want})
		if !errors.Is(err, want) || !strings.Contains(err.Error(), "CAP_NET_ADMIN") {
			t.Fatalf("Control error lost: %v", err)
		}
	}
	// An invalid descriptor exercises SetsockoptInt's error separately from Control.
	// QEMU may reject SO_MARK with ENOPROTOOPT before checking the descriptor;
	// verify that the actual syscall error is preserved rather than assuming EBADF.
	want := syscall.SetsockoptInt(-1, syscall.SOL_SOCKET, soMark, 1)
	if want == nil {
		t.Fatal("setsockopt on an invalid descriptor unexpectedly succeeded")
	}
	err := control("tcp4", "", fwmarkRawConn{fd: ^uintptr(0)})
	if !errors.Is(err, want) || !strings.Contains(err.Error(), "SO_MARK") {
		t.Fatalf("setsockopt error lost: %v; want cause %v", err, want)
	}
}

func TestFwmarkSocketBits(t *testing.T) {
	old := Fwmark
	t.Cleanup(func() { Fwmark = old })
	for _, family := range []struct {
		name string
		af   int
	}{
		{"tcp4", syscall.AF_INET},
		{"tcp6", syscall.AF_INET6},
	} {
		t.Run(family.name, func(t *testing.T) {
			fd, err := syscall.Socket(family.af, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, syscall.IPPROTO_TCP)
			if errors.Is(err, syscall.EAFNOSUPPORT) || errors.Is(err, syscall.EPROTONOSUPPORT) {
				t.Skipf("protocol family unavailable: %v", err)
			}
			if err != nil {
				t.Fatal(err)
			}
			defer syscall.Close(fd)
			if err := syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, soMark, 1); err != nil {
				if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.ENOPROTOOPT) {
					t.Skipf("SO_MARK unavailable without kernel support/capability: %v", err)
				}
				t.Fatal(err)
			}
			for _, mark := range []uint32{1, 0x80000000, 0xffffffff} {
				Fwmark = mark
				control := setFwmarkControl()
				Fwmark = 0 // The callback must keep the value it was created with.
				if err := control(family.name, "", fwmarkRawConn{fd: uintptr(fd)}); err != nil {
					t.Fatal(err)
				}
				got, err := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, soMark)
				if err != nil || uint32(got) != mark {
					t.Fatalf("SO_MARK = %#x, %v; want %#x", uint32(got), err, mark)
				}
			}
			// A disabled option must not clear an inherited/default socket mark.
			if setFwmarkControl() != nil {
				t.Fatal("disabled mark must leave existing socket settings alone")
			}
			if err := probeFwmark(0xffffffff); err != nil {
				t.Fatalf("preflight rejected a supported mark: %v", err)
			}
		})
	}
}
