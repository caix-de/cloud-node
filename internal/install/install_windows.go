//go:build windows

package install

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"

	"cloud-node/internal/config"
)

func isElevated() bool {
	return exec.Command("net", "session").Run() == nil
}

func installPlatform(token, url string, noSystemd bool) error {
	if !isElevated() {
		log.Printf("Warning: Not running as administrator")
	}

	if err := writeConfig(token, url); err != nil {
		return err
	}

	if _, err := os.Stat(config.BinaryFile); os.IsNotExist(err) {
		if err := copyExecutable(config.BinaryFile); err != nil {
			return err
		}
	}

	log.Printf("Installation completed. Binary: %s", config.BinaryFile)
	return nil
}

func copyExecutable(target string) error {
	source, err := os.Open(os.Args[0])
	if err != nil {
		return fmt.Errorf("failed to open source binary: %v", err)
	}
	defer source.Close()

	destination, err := os.Create(target)
	if err != nil {
		return fmt.Errorf("failed to create install file: %v", err)
	}
	defer destination.Close()

	if _, err := io.Copy(destination, source); err != nil {
		return fmt.Errorf("failed to copy binary: %v", err)
	}
	return nil
}
