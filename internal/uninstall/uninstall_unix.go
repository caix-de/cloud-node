//go:build !windows

package uninstall

import (
	"log"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"

	"cloud-node/internal/config"
)

const systemdDir = "/lib/systemd/system"

func isRoot() bool {
	currentUser, err := user.Current()
	if err != nil {
		log.Fatalf("[isRoot] Unable to get current user: %s", err)
	}
	return currentUser.Username == "root"
}

func uninstallPlatform() {
	if !isRoot() {
		log.Fatalf("Uninstallation requires root privileges")
	}

	removeIfExists(config.BinaryFile, "binary")
	removeIfExists(config.File, "config file")
	removeIfExists(config.Dir, "config directory")
	uninstallSystemd()
}

func removeIfExists(path, description string) {
	if _, err := os.Stat(path); err == nil {
		if err := os.Remove(path); err != nil {
			log.Fatalf("Failed to remove %s: %v", description, err)
		}
	}
}

func uninstallSystemd() {
	if _, err := os.Stat(systemdDir); os.IsNotExist(err) {
		return
	}

	exec.Command("systemctl", "stop", "cloud-node.service").Run()
	for _, unit := range []string{"cloud-node.service", "cloud-node-update.service", "cloud-node-update.timer"} {
		exec.Command("systemctl", "disable", unit).Run()
		os.Remove(filepath.Join(systemdDir, unit))
	}
	exec.Command("systemctl", "daemon-reload").Run()
}
