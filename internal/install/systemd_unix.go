//go:build !windows

package install

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

const systemdDir = "/lib/systemd/system"

const serviceUnit = `[Unit]
Description=Cloud Node Service

[Service]
ExecStart=/usr/local/bin/cloud-node
Restart=always
RestartSec=33s

[Install]
WantedBy=multi-user.target
`

const updateServiceUnit = `[Unit]
Description=Cloud Node Service

[Service]
ExecStart=/usr/local/bin/cloud-node update

[Install]
WantedBy=multi-user.target
`

const updateTimerUnit = `[Unit]
Description=Cloud Node Update Timer

[Timer]
OnBootSec=10min
OnUnitActiveSec=1d
Unit=cloud-node-update.service

[Install]
WantedBy=timers.target
`

// installSystemd creates and enables the service and the daily update timer.
// Errors are only logged.
func installSystemd() {
	if _, err := os.Stat(systemdDir); os.IsNotExist(err) {
		return
	}

	if _, err := writeUnit("cloud-node.service", serviceUnit); err != nil {
		log.Printf("Failed to create systemd service file: %v", err)
		return
	}
	enableUnit("cloud-node.service")

	if _, err := writeUnit("cloud-node-update.service", updateServiceUnit); err != nil {
		log.Printf("Failed to create systemd service file: %v", err)
	}

	created, err := writeUnit("cloud-node-update.timer", updateTimerUnit)
	if err != nil {
		log.Printf("Failed to create systemd timer file: %v", err)
	}
	if created || err != nil {
		enableUnit("cloud-node-update.timer")
	}
}

// writeUnit writes a unit file unless it already exists.
func writeUnit(name, content string) (created bool, err error) {
	path := filepath.Join(systemdDir, name)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		return false, nil
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return false, err
	}
	return true, nil
}

func enableUnit(name string) {
	if err := exec.Command("systemctl", "enable", "--now", name).Run(); err != nil {
		log.Printf("Failed to enable/start %s: %v", name, err)
	}
}
