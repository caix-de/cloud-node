package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// userConfigFile returns the per user configuration file of the client.
func userConfigFile() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".config", "cloud-node", "config.json"), nil
}

// ReadClientAPIKey returns the stored client API key, or "" if there is none.
func ReadClientAPIKey() (string, error) {
	path, err := userConfigFile()
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		log.Printf("config file not found: %s", path)
		return "", nil
	} else if err != nil {
		log.Printf("failed to check config file: %v", err)
		return "", nil
	}

	log.Printf("Using config file: %s", path)
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("failed to read config file: %v", err)
	}
	var values map[string]interface{}
	if err := json.Unmarshal(data, &values); err != nil {
		log.Printf("failed to parse config file: %v", err)
	}
	apiKey, _ := values["apikey"].(string)
	return apiKey, nil
}

// WriteClientAPIKey stores the client API key for later use.
func WriteClientAPIKey(apiKey string) error {
	path, err := userConfigFile()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %v", err)
	}

	content := fmt.Sprintf(`{"apikey": "%s"}`, apiKey)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		return fmt.Errorf("failed to write config file: %v", err)
	}
	log.Printf("API Key saved to config file: %s", path)
	return nil
}
