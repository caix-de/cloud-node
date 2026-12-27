package ipc

import (
	"path/filepath"
	"testing"
)

func useTempLockFile(t *testing.T) {
	t.Helper()
	previousPath := lockFilePath
	lockFilePath = filepath.Join(t.TempDir(), "sub", "cloud-node.lock")
	t.Cleanup(func() {
		ReleaseLock()
		lockHandle = nil
		lockFilePath = previousPath
	})
}

func TestPortRoundTrip(t *testing.T) {
	useTempLockFile(t)

	if err := AcquireLock(); err != nil {
		t.Fatal(err)
	}
	// The second value is shorter and must replace the first one completely.
	for _, want := range []int{54321, 80} {
		if err := WritePortToLockFile(want); err != nil {
			t.Fatal(err)
		}
		if got, err := ReadPortFromLockFile(); err != nil || got != want {
			t.Errorf("ReadPortFromLockFile() = %d, %v; want %d", got, err, want)
		}
	}
}

func TestMissingLockFile(t *testing.T) {
	useTempLockFile(t)

	if _, err := ReadPortFromLockFile(); err == nil {
		t.Error("expected an error")
	}
	if err := WritePortToLockFile(1); err == nil {
		t.Error("expected an error without a lock")
	}
}
