package daemon

import (
	"log"
	"os"
	"time"

	"cloud-node/internal/cloudapi"
	"cloud-node/internal/config"
)

// healthTimeoutSeconds is the time without health check before the daemon
// contacts the cloud server itself.
const healthTimeoutSeconds = 180

// secondsSinceHealthCheck counts the seconds since the last health check.
var secondsSinceHealthCheck int

func resetHealthCounter() {
	secondsSinceHealthCheck = 0
}

// monitorHealth exits the process if no health check arrived in time and the
// cloud server cannot be reached. The service supervisor restarts it.
func monitorHealth() {
	for {
		time.Sleep(1 * time.Second)
		secondsSinceHealthCheck++
		if secondsSinceHealthCheck < healthTimeoutSeconds {
			continue
		}

		log.Println("No health check for 3 minutes")
		err := sendHealthCheck()
		if err == nil {
			resetHealthCounter()
			continue
		}
		log.Printf("No health check error: %s", err)

		// TODO: only restart service 0 if other services are connected
		os.Exit(0)
	}
}

func sendHealthCheck() error {
	token, err := config.Token()
	if err != nil && token == "" {
		log.Fatalf("Failed to get token: %v", err)
	}
	url, err := config.URL()
	if err != nil {
		log.Fatalf("Failed to get dev URL: %v", err)
	}
	return cloudapi.CheckHealth(url, token)
}
