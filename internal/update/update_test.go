package update

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsNewer(t *testing.T) {
	tests := []struct {
		candidate, current string
		want               bool
	}{
		{"1.0.34", "1.0.33", true},
		{"1.0.33", "1.0.33", false},
		{"1.0.32", "1.0.33", false},
		{"1.1.0", "1.0.33", true},
		{"1.0.100", "1.0.33", true},
		{"1.0.9", "1.0.33", false},
		{"2.0", "1.9.9", true},
		{"1.0", "1.0.0", false},
	}
	for _, test := range tests {
		if got, err := isNewer(test.candidate, test.current); err != nil || got != test.want {
			t.Errorf("isNewer(%q, %q) = %v", test.candidate, test.current, got)
		}
	}
}

func TestIsNewerRejectsInvalidVersions(t *testing.T) {
	for _, candidate := range []string{"", "abc", "1..2", "1.-1", "<html>"} {
		if newer, err := isNewer(candidate, "1.0.33"); err == nil || newer {
			t.Errorf("isNewer(%q) = %v, %v", candidate, newer, err)
		}
	}
}

func TestVerifyChecksum(t *testing.T) {
	path := filepath.Join(t.TempDir(), "binary")
	if err := os.WriteFile(path, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}

	const checksum = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if err := verifyChecksum(path, checksum); err != nil {
		t.Error(err)
	}
	if err := verifyChecksum(path, "00"); err == nil {
		t.Error("wrong checksum accepted")
	}
	if err := verifyChecksum(path+".missing", checksum); err == nil {
		t.Error("missing file accepted")
	}
}
