package install

import (
	"fmt"
	"os"

	"cloud-node/internal/config"
)

// writeConfig creates the system configuration file. It fails if one exists.
func writeConfig(token, url string) error {
	if err := os.MkdirAll(config.Dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %v", err)
	}

	_, err := os.Stat(config.File)
	if err == nil {
		return fmt.Errorf("config file exists, please uninstall before installing again")
	}
	if !os.IsNotExist(err) {
		return nil
	}

	content := `{	"token": "` + token + `" }`
	if url != config.DefaultURL {
		content = `{	"token": "` + token + `", "devurl": "` + url + `"}`
	}
	if err := os.WriteFile(config.File, []byte(content), 0600); err != nil {
		return fmt.Errorf("failed to create config file: %v", err)
	}
	return nil
}
