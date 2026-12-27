package cli

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"cloud-node/internal/cloudapi"
	"cloud-node/internal/config"
	"cloud-node/internal/tunnel"
)

func connectSSH(serviceName string) {
	server, keyring := prepareConnection(serviceName)

	// TODO: choose between IPv4 and IPv6
	tunnel.ConnectStdio(keyring, server.Address())
}

func connectP2P(port, serviceName string) {
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber >= 65535 || portNumber <= 0 {
		log.Fatalf("Invalid port: %s", port)
	}

	server, keyring := prepareConnection(serviceName)
	tunnel.ListenP2P(keyring, server.Address(), portNumber)
}

// prepareConnection authenticates against the cloud server and returns the
// access server and credentials for a service.
func prepareConnection(serviceName string) (cloudapi.AccessServer, tunnel.Keyring) {
	url, err := config.URL()
	if err != nil {
		log.Printf("failed to get dev URL: %v", err)
		os.Exit(4)
	}

	log.Printf("Connecting via SSH to service %s", serviceName)

	apiKey, err := obtainAPIKey(url, serviceName)
	if err != nil {
		log.Fatalf("Failed to get API key: %v", err)
	}

	keyring, err := cloudapi.ClientCertificate(url, apiKey, serviceName)
	if err != nil {
		log.Fatalf("Failed to get client certificate: %v", err)
	}

	waitForAuthorization(url, serviceName, apiKey)

	server, err := cloudapi.RequestAccessServer(url, serviceName, apiKey)
	if err != nil {
		log.Printf("Failed to get access server: %v", err)
		os.Exit(1)
	}

	log.Printf("SSH connection details: %s:%s", server.IPv4, server.IPv4Port)
	return server, keyring
}

// obtainAPIKey renews the stored API key and saves it if it changed.
func obtainAPIKey(url, serviceName string) (string, error) {
	currentKey, err := config.ReadClientAPIKey()
	if err != nil {
		log.Printf("Failed to read API key from config: %v", err)
	}

	newKey, err := cloudapi.RequestAPIKey(url, serviceName, currentKey)
	if err != nil {
		return "", err
	}

	if newKey != "" && newKey != currentKey {
		log.Printf("Received a new API key")
		go config.WriteClientAPIKey(newKey)
	}
	return newKey, nil
}

// waitForAuthorization polls until the connection is allowed. If the user has
// to confirm it, the confirmation page is opened in the browser.
func waitForAuthorization(url, serviceName, apiKey string) {
	urlShown := false
	for {
		authURL, err := cloudapi.RequestSSH(url, serviceName, apiKey)
		if err == nil {
			break
		}
		if !errors.Is(err, cloudapi.ErrAuthRequired) {
			log.Printf("Failed to get SSH connection URL: %v", err)
			os.Exit(1)
		}

		if !urlShown {
			fmt.Fprintf(os.Stderr, "\n\nPlease confirm E-Mail validating:\n\n\t%s\n\n", authURL)
			go openBrowser(authURL)
			urlShown = true
		}
		time.Sleep(2 * time.Second)
	}
	log.Printf("Successfully. Ready to connect SSH")
}
