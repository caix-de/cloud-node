package cloudapi

import (
	"strings"
	"testing"
)

var unexpectedResponses = []string{
	"",
	"<html>502 Bad Gateway</html>",
	"[]",
	`{"error":"invalid token"}`,
}

func TestParseKeyringRejectsUnexpectedResponses(t *testing.T) {
	responses := append([]string{
		"null",
		`{}`,
		`{"cert":1,"key":2,"ca":3}`,
		`{"cert":null,"key":null,"ca":null}`,
		`{"cert":"x","key":"y","ca":"z"}`,
	}, unexpectedResponses...)

	for _, response := range responses {
		if _, err := parseKeyring(strings.NewReader(response)); err == nil {
			t.Errorf("%q: expected an error", response)
		}
	}
}

func TestParseAccessServers(t *testing.T) {
	for _, response := range append([]string{`{"nodes":"x"}`, `{"nodes":[1]}`}, unexpectedResponses...) {
		if _, err := parseAccessServers(strings.NewReader(response)); err == nil {
			t.Errorf("%q: expected an error", response)
		}
	}

	for _, response := range []string{`{}`, `{"nodes":null}`, `{"nodes":[]}`} {
		if servers, err := parseAccessServers(strings.NewReader(response)); err != nil || len(servers) != 0 {
			t.Errorf("%q: %v, %v", response, servers, err)
		}
	}

	servers, err := parseAccessServers(strings.NewReader(`{"nodes":[{"ipv4":"192.0.2.1","ipv4_port":"443"}]}`))
	if err != nil || len(servers) != 1 || servers[0].Address() != "192.0.2.1:443" {
		t.Errorf("unexpected result: %v, %v", servers, err)
	}
}
