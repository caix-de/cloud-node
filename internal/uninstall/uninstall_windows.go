//go:build windows

package uninstall

import (
	"log"
	"os"

	"cloud-node/internal/config"
)

func uninstallPlatform() {
	removeIfExists(config.BinaryFile, "binary")
	removeIfExists(config.File, "config file")
	removeIfExists(config.Dir, "config directory")
}

func removeIfExists(path, description string) {
	if _, err := os.Stat(path); err == nil {
		if err := os.Remove(path); err != nil {
			log.Printf("Warning: Failed to remove %s: %v", description, err)
		}
	}
}
