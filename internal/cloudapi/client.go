package cloudapi

// Requests made by the "connect ssh" and "connect p2p" commands.

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"cloud-node/internal/tunnel"
	"cloud-node/internal/version"
)

// ErrAuthRequired means the user still has to confirm the connection.
var ErrAuthRequired = errors.New("authentication needed")

// AuthRequiredError carries the URL the user has to open to confirm a
// connection. It matches ErrAuthRequired with errors.Is.
type AuthRequiredError struct {
	URL string
}

func (e *AuthRequiredError) Error() string {
	return fmt.Sprintf("%s: %s", ErrAuthRequired, e.URL)
}

func (e *AuthRequiredError) Unwrap() error {
	return ErrAuthRequired
}

type serviceRequest struct {
	Service string `json:"service"`
	APIKey  string `json:"apikey"`
	Version string `json:"version"`
}

func marshalServiceRequest(service, apiKey string) ([]byte, error) {
	return json.Marshal(serviceRequest{Service: service, APIKey: apiKey, Version: version.Get()})
}

// RequestAPIKey sends the current API key (may be empty) and returns the key to
// use from now on.
func RequestAPIKey(baseURL, service, currentKey string) (string, error) {
	body, err := marshalServiceRequest(service, currentKey)
	if err != nil {
		return "", err
	}

	resp, err := post(baseURL+"/api/cloud-node/request-apikey", body)
	if err != nil {
		return "", fmt.Errorf("failed to request API key: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API request failed with status: %s", resp.Status)
	}

	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("failed to parse API response: %v", err)
	}
	apiKey, ok := data["apikey"].(string)
	if !ok {
		return "", fmt.Errorf("api key not found in API response")
	}
	return apiKey, nil
}

// ClientCertificate requests the certificate for connecting to a service. If
// the user has to confirm the connection first, it returns an
// AuthRequiredError with the confirmation URL.
func ClientCertificate(baseURL, apiKey, service string) (tunnel.Keyring, error) {
	log.Printf("Requesting certificate from %s...", baseURL)

	body, err := marshalServiceRequest(service, apiKey)
	if err != nil {
		return tunnel.Keyring{}, err
	}

	for attempt := 1; attempt <= 5; attempt++ {
		resp, err := post(baseURL+"/api/cloud-node/register-client", body)
		if err != nil {
			return tunnel.Keyring{}, err
		}
		data, err := decodeObject(resp.Body)
		resp.Body.Close()
		if err != nil {
			return tunnel.Keyring{}, err
		}
		if _, ok := data["key"]; ok {
			return keyringFrom(data)
		}
		if raw, ok := data["auth_service_url"]; ok && string(raw) != "null" {
			var authURL string
			if err := json.Unmarshal(raw, &authURL); err != nil {
				return tunnel.Keyring{}, fmt.Errorf("invalid server response: %w", err)
			}
			return tunnel.Keyring{}, &AuthRequiredError{URL: authURL}
		}
		if attempt < 5 {
			time.Sleep(5 * time.Second)
		}
	}
	return tunnel.Keyring{}, errors.New("no certificate after several attempts")
}

// RequestSSH asks for permission to connect. If the user has to confirm first,
// it returns the confirmation URL together with ErrAuthRequired.
func RequestSSH(baseURL, service, apiKey string) (string, error) {
	body, err := marshalServiceRequest(service, apiKey)
	if err != nil {
		return "", err
	}
	resp, err := post(baseURL+"/api/cloud-node/request-ssh", body)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API request failed with status: %s", resp.Status)
	}

	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("failed to parse API response: %v", err)
	}
	if data["auth_service_url"] != nil {
		authURL, _ := data["auth_service_url"].(string)
		return authURL, ErrAuthRequired
	}
	return "", nil
}

// RequestAccessServer returns the access server for a confirmed connection.
func RequestAccessServer(baseURL, service, apiKey string) (AccessServer, error) {
	body, err := marshalServiceRequest(service, apiKey)
	if err != nil {
		return AccessServer{}, err
	}
	resp, err := post(baseURL+"/api/cloud-node/request-access-server", body)
	if err != nil {
		return AccessServer{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return AccessServer{}, fmt.Errorf("API request failed with status: %s", resp.Status)
	}

	// This endpoint answers with a single host/port pair, not a node list.
	var result struct {
		Host string `json:"host"`
		Port string `json:"port"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return AccessServer{}, fmt.Errorf("invalid server response: %w", err)
	}

	if result.Host == "" || result.Port == "" {
		return AccessServer{}, errors.New("server response did not contain an access server")
	}
	return AccessServer{IPv4: result.Host, IPv4Port: result.Port}, nil
}
