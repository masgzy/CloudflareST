//go:build !linux || android

package task

import "testing"

func TestFwmarkUnsupportedPlatform(t *testing.T) {
	old := Fwmark
	t.Cleanup(func() { Fwmark = old })
	Fwmark = 0xffffffff
	if err := ValidateFwmark(); err != nil {
		t.Fatalf("unsupported platform should preserve the warning/no-op behavior: %v", err)
	}
	if setFwmarkControl() != nil {
		t.Fatal("unsupported platform must not install a socket callback")
	}
}
