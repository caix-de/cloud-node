// Package config provides the platform specific paths and reads and writes the
// configuration files.
package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

// DefaultURL is the cloud server used if none is configured.
const DefaultURL = "https://cloud.caix.de"

// Debug enables additional log output.
var Debug = false

// Token returns the node token from the system configuration file.
// A missing or malformed file terminates the process.
func Token() (string, error) {
	data, err := os.ReadFile(File)
	if err != nil {
		log.Fatalf("Failed to get token: %v", err)
	}
	values := make(map[string]interface{})
	if err := json.Unmarshal(data, &values); err != nil {
		log.Fatalf("Failed to parse config file: %v", err)
	}
	value, ok := values["token"]
	if !ok {
		return "", fmt.Errorf("token not found in config")
	}
	token, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("token is not a string")
	}
	return token, nil
}

// URL returns the configured cloud server URL, or DefaultURL.
func URL() (string, error) {
	data, err := os.ReadFile(File)
	if err != nil {
		if Debug {
			log.Printf("No config file found: %s", File)
		}
		return DefaultURL, nil
	}
	values := make(map[string]interface{})
	if err := json.Unmarshal(data, &values); err != nil {
		log.Fatalf("Failed to parse config file: %v", err)
	}
	url, ok := values["devurl"]
	if !ok {
		return DefaultURL, nil
	}
	if Debug {
		log.Printf("Dev URL from config: %s", url)
	}
	return url.(string), nil
}
