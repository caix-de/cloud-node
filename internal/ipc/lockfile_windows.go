//go:build windows

package ipc

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const stillActive = 259

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procOpenProcess        = kernel32.NewProc("OpenProcess")
	procGetExitCodeProcess = kernel32.NewProc("GetExitCodeProcess")
	procCloseHandle        = kernel32.NewProc("CloseHandle")
)

func init() {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		localAppData = os.Getenv("TEMP")
	}
	lockFilePath = filepath.Join(localAppData, "cloud-node", "cloud-node.lock")
}

func isProcessAlive(pid int) bool {
	const processQueryLimitedInformation = 0x1000

	handle, _, _ := procOpenProcess.Call(
		processQueryLimitedInformation,
		0,
		uintptr(pid),
	)
	if handle == 0 {
		return false
	}
	defer procCloseHandle.Call(handle)

	var exitCode uint32
	procGetExitCodeProcess.Call(handle, uintptr(unsafe.Pointer(&exitCode)))
	return exitCode == stillActive
}

// AcquireLock creates the lock file exclusively.
func AcquireLock() error {
	dir := filepath.Dir(lockFilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create lock directory: %w", err)
	}

	file, err := os.OpenFile(lockFilePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		// Lock file exists - check if the server is still running
		data, readErr := os.ReadFile(lockFilePath)
		if readErr == nil {
			pid, parseErr := strconv.Atoi(strings.TrimSpace(string(data)))
			if parseErr == nil && isProcessAlive(pid) {
				return fmt.Errorf("failed to acquire lock (server already running with PID %d)", pid)
			}
		}
		// Stale lock, remove and retry
		os.Remove(lockFilePath)
		file, err = os.OpenFile(lockFilePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("failed to create lock file: %w", err)
		}
	}

	// Write our PID to the lock file
	fmt.Fprintf(file, "%d", os.Getpid())
	lockHandle = file
	return nil
}

// ReleaseLock closes and removes the lock file, if this process holds it.
func ReleaseLock() {
	if lockHandle != nil {
		lockHandle.Close()
		os.Remove(lockFilePath)
		lockHandle = nil
	}
}
