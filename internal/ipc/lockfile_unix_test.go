//go:build !windows

package ipc

import "testing"

func TestLockIsExclusive(t *testing.T) {
	useTempLockFile(t)

	if err := AcquireLock(); err != nil {
		t.Fatal(err)
	}
	first := lockHandle
	if err := AcquireLock(); err == nil {
		t.Error("second lock must fail")
	}
	if lockHandle != first {
		t.Error("failed attempt replaced the lock handle")
	}
}
