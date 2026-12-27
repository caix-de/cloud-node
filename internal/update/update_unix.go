//go:build !windows

package update

import (
	"log"
	"os"
	"os/exec"
	"time"

	"cloud-node/internal/config"
)

func preUpdateHook(path string) {
	if err := os.Chmod(path, 0755); err != nil {
		log.Printf("Failed to set executable permissions on %s: %v", path, err)
	}
}

func postUpdateHook(version string) {
	if err := os.Chmod(config.BinaryFile, 0755); err != nil {
		log.Println("Failed to set executable permissions.")
	}

	if _, err := exec.LookPath("systemctl"); err != nil {
		log.Println("Please restart the application to apply the update.")
		return
	}

	log.Println("Restarting service after update to version: " + version)
	go func() {
		// Give the daemon time to answer the request first.
		time.Sleep(2 * time.Second)
		exec.Command("systemctl", "restart", "cloud-node").Run()
	}()
}
