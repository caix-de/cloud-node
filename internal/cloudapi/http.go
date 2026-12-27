// Package cloudapi contains all requests to the cloud server.
package cloudapi

import (
	"bytes"
	"net/http"
	"time"
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

// post sends a JSON body to the cloud server.
func post(url string, body []byte) (*http.Response, error) {
	return httpClient.Post(url, "application/json", bytes.NewReader(body))
}
