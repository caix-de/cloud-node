package install

import (
	"path/filepath"
	"testing"

	"cloud-node/internal/config"
)

func useTempConfig(t *testing.T) {
	t.Helper()
	previousDir, previousFile := config.Dir, config.File
	config.Dir = filepath.Join(t.TempDir(), "cloud-node")
	config.File = filepath.Join(config.Dir, "config.json")
	t.Cleanup(func() { config.Dir, config.File = previousDir, previousFile })
}

func TestWriteConfig(t *testing.T) {
	for _, url := range []string{config.DefaultURL, "http://localhost:8080"} {
		useTempConfig(t)
		if err := writeConfig("abc", url); err != nil {
			t.Fatal(err)
		}

		// What the installer writes must be readable by the daemon.
		if token, err := config.Token(); err != nil || token != "abc" {
			t.Errorf("Token() = %q, %v", token, err)
		}
		if got, err := config.URL(); err != nil || got != url {
			t.Errorf("URL() = %q, %v; want %q", got, err, url)
		}
	}
}

func TestWriteConfigKeepsExistingFile(t *testing.T) {
	useTempConfig(t)
	if err := writeConfig("first", config.DefaultURL); err != nil {
		t.Fatal(err)
	}
	if err := writeConfig("second", config.DefaultURL); err == nil {
		t.Fatal("expected an error")
	}

	if token, _ := config.Token(); token != "first" {
		t.Errorf("config was overwritten, token is %q", token)
	}
}
