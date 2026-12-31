package cloudapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientCertificateReturnsAuthURL(t *testing.T) {
	const authURL = "https://cloud.example/auth/confirm"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/cloud-node/register-client" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"auth_service_url":"` + authURL + `"}`))
	}))
	defer server.Close()

	_, err := ClientCertificate(server.URL, "key", "service")
	if !errors.Is(err, ErrAuthRequired) {
		t.Fatalf("expected ErrAuthRequired, got %v", err)
	}
	var authErr *AuthRequiredError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected AuthRequiredError, got %T", err)
	}
	if authErr.URL != authURL {
		t.Errorf("URL = %q, want %q", authErr.URL, authURL)
	}
}
