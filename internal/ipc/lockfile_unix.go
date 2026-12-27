//go:build !windows

package ipc

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func init() {
	lockFilePath = "/run/cloud-node"
}

// AcquireLock creates and locks the lock file.
func AcquireLock() error {
	dir := filepath.Dir(lockFilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create lock directory: %w", err)
	}

	file, err := os.OpenFile(lockFilePath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("failed to open lock file: %w", err)
	}

	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return fmt.Errorf("failed to acquire lock (server already running?): %w", err)
	}

	lockHandle = file
	return nil
}

// ReleaseLock unlocks and removes the lock file, if this process holds it.
func ReleaseLock() {
	if lockHandle != nil {
		syscall.Flock(int(lockHandle.Fd()), syscall.LOCK_UN)
		lockHandle.Close()
		os.Remove(lockFilePath)
	}
}
