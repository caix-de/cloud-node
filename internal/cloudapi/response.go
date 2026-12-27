package cloudapi

// Parsing of server responses. Unexpected content results in an error.

import (
	"encoding/json"
	"fmt"
	"io"

	"cloud-node/internal/tunnel"
)

// decodeObject reads a JSON object and turns an "error" field into an error.
func decodeObject(body io.Reader) (map[string]json.RawMessage, error) {
	var data map[string]json.RawMessage
	if err := json.NewDecoder(body).Decode(&data); err != nil {
		return nil, fmt.Errorf("invalid server response: %w", err)
	}
	if message, ok := data["error"]; ok && string(message) != "null" {
		return nil, fmt.Errorf("server error: %s", message)
	}
	return data, nil
}

// keyringFrom extracts and validates the credentials of a response.
func keyringFrom(data map[string]json.RawMessage) (tunnel.Keyring, error) {
	var keyring tunnel.Keyring
	fields := map[string]*string{"cert": &keyring.Certificate, "key": &keyring.Key, "ca": &keyring.CA}
	for name, target := range fields {
		if err := json.Unmarshal(data[name], target); err != nil {
			return tunnel.Keyring{}, fmt.Errorf("invalid server response: missing or invalid %q", name)
		}
	}
	if err := keyring.Validate(); err != nil {
		return tunnel.Keyring{}, fmt.Errorf("invalid server response: %w", err)
	}
	return keyring, nil
}

func parseKeyring(body io.Reader) (tunnel.Keyring, error) {
	data, err := decodeObject(body)
	if err != nil {
		return tunnel.Keyring{}, err
	}
	return keyringFrom(data)
}

// parseAccessServers reads the "nodes" list, which may be missing or empty.
func parseAccessServers(body io.Reader) ([]AccessServer, error) {
	data, err := decodeObject(body)
	if err != nil {
		return nil, err
	}
	nodes, ok := data["nodes"]
	if !ok {
		return nil, nil
	}
	var servers []AccessServer
	if err := json.Unmarshal(nodes, &servers); err != nil {
		return nil, fmt.Errorf("invalid server response: %w", err)
	}
	return servers, nil
}
