// Package daemon implements the background process: the local HTTP API, the
// tunnel connections and the health monitoring.
package daemon

import (
	"log"
	"net"
	"net/http"
	"time"

	"cloud-node/internal/ipc"
	"cloud-node/internal/version"
)

var (
	// debug enables additional log output.
	debug = true

	startTime         time.Time
	activeConnections int
)

// Run starts the daemon and blocks forever.
func Run() {
	go maintainNodeTunnel()
	go monitorHealth()
	serveLocalAPI()
}

func serveLocalAPI() {
	startTime = time.Now()

	if err := ipc.AcquireLock(); err != nil {
		log.Fatalf("Failed to acquire lock: %v", err)
	}
	defer ipc.ReleaseLock()

	// Listen on a random free port and publish it in the lock file.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("Failed to find available port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := ipc.WritePortToLockFile(port); err != nil {
		log.Fatalf("Failed to write port to lock file: %v", err)
	}

	log.Printf("Starting cloud-node server, version %s on port %d", version.Get(), port)

	if err := http.Serve(listener, newHandler()); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
