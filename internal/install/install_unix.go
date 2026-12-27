//go:build !windows

package install

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"cloud-node/internal/config"
)

func installPlatform(token, url string, noSystemd bool) error {
	if err := writeConfig(token, url); err != nil {
		return err
	}

	if _, err := os.Stat(config.BinaryFile); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(config.BinaryFile), 0755); err != nil {
			return fmt.Errorf("failed to create install directory: %v", err)
		}
		if err := exec.Command("cp", os.Args[0], config.BinaryFile).Run(); err != nil {
			return fmt.Errorf("failed to copy binary: %v", err)
		}
	}
	if err := os.Chmod(config.BinaryFile, 0755); err != nil {
		return fmt.Errorf("failed to set permissions: %v", err)
	}

	if noSystemd {
		log.Printf("Skipping systemd installation due to --no-systemd flag")
		return nil
	}

	installSystemd()
	return nil
}
