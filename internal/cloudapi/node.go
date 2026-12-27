package cloudapi

// Requests made by the daemon of an installed node.

import (
	"encoding/json"
	"fmt"
	"io"
	"log"

	"cloud-node/internal/tunnel"
	"cloud-node/internal/version"
)

// Debug enables additional log output.
var Debug = false

// AccessServer is an endpoint that a tunnel can connect to.
type AccessServer struct {
	IPv4     string `json:"ipv4"`
	IPv4Port string `json:"ipv4_port"`
	IPv6     string `json:"ipv6"`
	IPv6Port string `json:"ipv6_port"`
}

// Address returns the IPv4 "host:port" of the access server.
func (s AccessServer) Address() string {
	return s.IPv4 + ":" + s.IPv4Port
}

// RegisterNode requests the certificate of this node.
func RegisterNode(baseURL, token string) (tunnel.Keyring, error) {
	log.Printf("Requesting certificate from %s...", baseURL)

	body := []byte(`{
		"token": "` + token + `",
		"version": "` + version.Get() + `"
	}`)

	resp, err := post(baseURL+"/api/node/register", body)
	if err != nil {
		return tunnel.Keyring{}, err
	}
	defer resp.Body.Close()

	keyring, err := parseKeyring(resp.Body)
	if err != nil {
		return tunnel.Keyring{}, fmt.Errorf("%w (status %s)", err, resp.Status)
	}
	return keyring, nil
}

// AccessServers returns the access servers for a service.
func AccessServers(baseURL, token string, serviceID int) ([]AccessServer, error) {
	log.Printf("Requesting access server for service %d...", serviceID)

	body := []byte(`{
		"token": "` + token + `",
		"service": "` + fmt.Sprint(serviceID) + `",
		"version": "` + version.Get() + `"
	}`)

	resp, err := post(baseURL+"/api/node/access-server", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	servers, err := parseAccessServers(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w (status %s)", err, resp.Status)
	}
	if Debug {
		log.Printf("Access servers: %+v", servers)
	}
	return servers, nil
}

// CheckHealth reports the node to the cloud server and expects status "OK".
func CheckHealth(baseURL, token string) error {
	body, err := json.Marshal(struct {
		APIKey  string `json:"apikey"`
		Version string `json:"version"`
	}{APIKey: token, Version: version.Get()})
	if err != nil {
		return fmt.Errorf("failed to marshal health request: %v", err)
	}

	resp, err := post(baseURL+"/api/cloud-node/health", body)
	if err != nil {
		return fmt.Errorf("health check request failed: %v", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read health check response: %v", err)
	}

	var health struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(responseBody, &health); err != nil {
		return fmt.Errorf("failed to parse health check response: %v", err)
	}
	if health.Status != "OK" {
		return fmt.Errorf("health check returned status: %s", health.Status)
	}
	return nil
}
