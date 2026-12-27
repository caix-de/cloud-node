package ipc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"
)

var (
	// probeClient is used for health checks of the daemon.
	probeClient = &http.Client{Timeout: 5 * time.Second}
	// commandClient allows for long running commands such as an update.
	commandClient = &http.Client{Timeout: 15 * time.Minute}
)

// Send posts a request to the daemon listening on the given local port.
func Send(port int, req Request) (*Response, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpResp, err := commandClient.Post(localURL(port, "/api"), "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	var resp Response
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// IsDaemonRunning reports whether the daemon answers its health endpoint.
func IsDaemonRunning() bool {
	port, err := ReadPortFromLockFile()
	if err != nil {
		return false
	}

	resp, err := probeClient.Get(localURL(port, "/health"))
	if err != nil {
		ReleaseLock()
		return false
	}
	resp.Body.Close()
	return true
}

// StartDaemon launches this executable without arguments as a detached process.
func StartDaemon() {
	// Stdin, stdout and stderr stay nil, which connects them to the null device.
	cmd := exec.Command(os.Args[0])
	if err := cmd.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	cmd.Process.Release()
}

// WaitForDaemon waits up to 5 seconds for the daemon and returns its port.
func WaitForDaemon() (int, error) {
	for attempt := 0; attempt < 50; attempt++ {
		port, err := ReadPortFromLockFile()
		if port > 0 && err == nil {
			resp, err := probeClient.Get(localURL(port, "/health"))
			if err == nil {
				resp.Body.Close()
				return port, nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return 0, fmt.Errorf("timeout waiting for server to start")
}

func localURL(port int, path string) string {
	return fmt.Sprintf("http://127.0.0.1:%d%s", port, path)
}
