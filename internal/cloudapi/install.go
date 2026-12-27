package cloudapi

// Requests made during installation.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// RequestTunnelToken creates a new tunnel and returns its token.
func RequestTunnelToken(baseURL, name, email, password string) (string, error) {
	if name == "" || email == "" || password == "" {
		return "", fmt.Errorf("tunnel name, user email, and password are required")
	}

	body, err := json.Marshal(struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}{Name: name, Email: email, Password: password})
	if err != nil {
		return "", fmt.Errorf("encode request: %w", err)
	}

	resp, err := post(strings.TrimRight(baseURL, "/")+"/api/tunnels/token", body)
	if err != nil {
		return "", fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("server returned %s", resp.Status)
	}

	var data struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if data.Token == "" {
		return "", fmt.Errorf("server response did not contain a token")
	}
	return data.Token, nil
}

// IsValidToken reports whether the server accepts the token.
func IsValidToken(baseURL, token string) bool {
	url := strings.TrimRight(baseURL, "/") + "/api/cloud-node/register-token"
	resp, err := post(url, []byte(fmt.Sprintf(`{ "token": "%s" }`, token)))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
