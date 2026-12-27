package config

// Missing and malformed files terminate the process and are not tested here.

import (
	"os"
	"path/filepath"
	"testing"
)

func useConfigFile(t *testing.T, content string) {
	t.Helper()
	previous := File
	File = filepath.Join(t.TempDir(), "config.json")
	t.Cleanup(func() { File = previous })

	if content != "" {
		if err := os.WriteFile(File, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestToken(t *testing.T) {
	useConfigFile(t, `{"token":"abc"}`)
	if token, err := Token(); err != nil || token != "abc" {
		t.Errorf("Token() = %q, %v", token, err)
	}
}

func TestTokenErrors(t *testing.T) {
	for _, content := range []string{`{}`, `{"token":1}`} {
		useConfigFile(t, content)
		if _, err := Token(); err == nil {
			t.Errorf("Token() with %s: expected an error", content)
		}
	}
}

func TestURL(t *testing.T) {
	tests := map[string]string{
		"":                              DefaultURL,
		`{"token":"abc"}`:               DefaultURL,
		`{"devurl":"http://localhost"}`: "http://localhost",
	}
	for content, want := range tests {
		useConfigFile(t, content)
		if url, err := URL(); err != nil || url != want {
			t.Errorf("URL() with %q = %q, %v; want %q", content, url, err, want)
		}
	}
}

func TestClientAPIKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows

	if key, err := ReadClientAPIKey(); err != nil || key != "" {
		t.Fatalf("without file: %q, %v", key, err)
	}
	if err := WriteClientAPIKey("secret"); err != nil {
		t.Fatal(err)
	}
	if key, err := ReadClientAPIKey(); err != nil || key != "secret" {
		t.Errorf("ReadClientAPIKey() = %q, %v", key, err)
	}
}
