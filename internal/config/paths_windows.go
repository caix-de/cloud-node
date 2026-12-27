//go:build windows

package config

import (
	"os"
	"path/filepath"
)

// Installation paths. They are variables so that tests can redirect them.
var (
	Dir        string
	File       string
	BinaryFile string
	UpdateFile string // download target of updates
)

func init() {
	appData := os.Getenv("LOCALAPPDATA")
	if appData == "" {
		appData = os.Getenv("APPDATA")
	}
	Dir = filepath.Join(appData, "cloud-node")
	os.MkdirAll(Dir, 0755)
	File = filepath.Join(Dir, "config.json")
	BinaryFile = filepath.Join(Dir, "cloud-node.exe")
	UpdateFile = filepath.Join(Dir, ".cloud-node.tmp")
}
