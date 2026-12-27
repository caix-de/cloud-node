package daemon

// These tests cover the local daemon API only. Commands which contact the cloud
// server or exit the process are not executed.

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cloud-node/internal/ipc"
	"cloud-node/internal/version"
)

// startHandler serves the real local API and returns its port.
func startHandler(t *testing.T) (*httptest.Server, int) {
	t.Helper()
	server := httptest.NewServer(newHandler())
	t.Cleanup(server.Close)
	return server, server.Listener.Addr().(*net.TCPAddr).Port
}

func TestLocalAPIRoundTrip(t *testing.T) {
	_, port := startHandler(t)

	resp, err := ipc.Send(port, ipc.Request{Command: "version"})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Success || resp.Data != version.Get() {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestCommandErrors(t *testing.T) {
	tests := []struct {
		command string
		args    map[string]string
		message string
	}{
		{"bogus", nil, "Unknown command"},
		{"connect", nil, "Service required (-s flag)"},
		{"connect", map[string]string{"service": "x"}, "Invalid service"},
		{"connect", map[string]string{"service": "1"}, "Invalid connection parameters"},
		{"connect", map[string]string{"service": "1", "host": "h", "port": "x"}, "Invalid port"},
		{"disconnect", nil, "Service ID required (-s flag)"},
		{"disconnect", map[string]string{"service": "x"}, "Invalid service ID"},
		{"disconnect", map[string]string{"service": "999"}, "Disconnect failed: no active connection for service 999"},
	}

	for _, test := range tests {
		resp := handleCommand(ipc.Request{Command: test.command, Args: test.args})
		if resp.Success || resp.Message != test.message {
			t.Errorf("%s %v: got %+v, want failure %q", test.command, test.args, resp, test.message)
		}
	}
}

func TestStatusAndHelp(t *testing.T) {
	startTime = time.Now()

	status := handleCommand(ipc.Request{Command: "status"})
	if !status.Success || !strings.Contains(status.Data, "Active Connections: 0") {
		t.Errorf("unexpected status: %+v", status)
	}

	help := handleCommand(ipc.Request{Command: "help"})
	if !help.Success || help.Data != ipc.HelpText {
		t.Error("help does not return the help text")
	}
}

func TestAPIRejectsWrongRequests(t *testing.T) {
	server, _ := startHandler(t)

	resp, err := http.Get(server.URL + "/api")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET /api: status %d", resp.StatusCode)
	}

	recorder := httptest.NewRecorder()
	newHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api", strings.NewReader("{")))
	if !strings.Contains(recorder.Body.String(), "Invalid request") {
		t.Errorf("malformed JSON: %s", recorder.Body)
	}
}

func TestHealthResetsCounter(t *testing.T) {
	secondsSinceHealthCheck = 42

	recorder := httptest.NewRecorder()
	newHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))

	if recorder.Body.String() != "OK" || secondsSinceHealthCheck != 0 {
		t.Errorf("body %q, counter %d", recorder.Body, secondsSinceHealthCheck)
	}
}

func TestFormatUptime(t *testing.T) {
	tests := map[time.Duration]string{
		0:                          "0 seconds",
		61 * time.Second:           "1 minutes, 1 seconds",
		time.Hour:                  "1 hours, 0 minutes, 0 seconds",
		25*time.Hour + time.Second: "1 days, 1 hours, 0 minutes, 1 seconds",
		59 * time.Minute:           "59 minutes, 0 seconds",
	}
	for duration, want := range tests {
		if got := formatUptime(duration); got != want {
			t.Errorf("formatUptime(%v) = %q, want %q", duration, got, want)
		}
	}
}
