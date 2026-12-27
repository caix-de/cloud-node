package ipc

// The lock file ensures a single daemon instance and publishes its port.

import (
	"fmt"
	"os"
)

var (
	lockFilePath string
	lockHandle   *os.File
)

// WritePortToLockFile stores the daemon port in the acquired lock file.
func WritePortToLockFile(port int) error {
	if lockHandle == nil {
		return fmt.Errorf("lock file not open")
	}

	if err := lockHandle.Truncate(0); err != nil {
		return err
	}
	if _, err := lockHandle.Seek(0, 0); err != nil {
		return err
	}
	_, err := fmt.Fprintf(lockHandle, "%d\n", port)
	return err
}

// ReadPortFromLockFile returns the port of the daemon.
func ReadPortFromLockFile() (int, error) {
	data, err := os.ReadFile(lockFilePath)
	if err != nil {
		return 0, err
	}

	var port int
	_, err = fmt.Sscanf(string(data), "%d", &port)
	return port, err
}
