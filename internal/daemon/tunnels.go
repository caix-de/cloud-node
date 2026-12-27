package daemon

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"cloud-node/internal/cloudapi"
	"cloud-node/internal/config"
	"cloud-node/internal/ipc"
	"cloud-node/internal/tunnel"
)

const (
	retryDelay     = 15 * time.Second
	reconnectDelay = 2 * time.Second
)

// maintainNodeTunnel keeps the management tunnel (service 0) open, which
// forwards to the local API of this daemon.
func maintainNodeTunnel() {
	log.Println("Starting initial connection handler")
	token, err := config.Token()
	if err != nil && token == "" {
		log.Fatalf("Failed to get token: %v", err)
	}
	url, err := config.URL()
	if err != nil {
		log.Fatalf("Failed to get dev URL: %v", err)
	}

	// The management tunnel is never cancelled.
	ctx := context.Background()
	keyring, _ := registerNode(ctx, url, token)

	for {
		servers, err := cloudapi.AccessServers(url, token, 0)
		if err != nil {
			log.Printf("Failed to get access servers: %v", err)
		}
		if len(servers) == 0 {
			log.Println("No access servers available, retrying in 15 seconds...")
			time.Sleep(retryDelay)
			continue
		}

		port, err := ipc.WaitForDaemon()
		if err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
		log.Printf("Port %d ", port)

		for _, server := range servers {
			log.Printf("Connect Access Server: %+v", server.Address())
			activeConnections++
			tunnel.Serve(ctx, keyring, server.Address(), "localhost:"+fmt.Sprint(port), 0)
			activeConnections--
			log.Printf("Disconnect Access Server: %+v", server.Address())
		}
		time.Sleep(reconnectDelay)
	}
}

// forwardService exposes host:port through the tunnel of a service and
// reconnects until the service is disconnected.
func forwardService(host string, port, serviceID int) error {
	log.Printf("Starting connection handler for host %s : %d and service %d", host, port, serviceID)

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", host, port), 2*time.Second)
	if err != nil {
		log.Printf("Host %s:%d is not reachable: %v", host, port, err)
		return fmt.Errorf("host %s:%d is not reachable: %v", host, port, err)
	}
	conn.Close()
	log.Printf("Host %s:%d is reachable", host, port)

	token, err := config.Token()
	if err != nil && token == "" {
		return fmt.Errorf("failed to get token: %v", err)
	}
	url, err := config.URL()
	if err != nil {
		return fmt.Errorf("failed to get dev URL: %v", err)
	}

	ctx, done := services.start(serviceID)
	defer done()

	keyring, ok := registerNode(ctx, url, token)
	if !ok {
		return nil
	}

	for ctx.Err() == nil {
		servers, err := cloudapi.AccessServers(url, token, serviceID)
		if err != nil {
			log.Printf("Failed to get access servers: %v", err)
		}

		if serviceID == 0 {
			host = "localhost"
			daemonPort, err := ipc.WaitForDaemon()
			if err != nil {
				log.Fatalf("Failed to start server: %v", err)
			}
			if debug {
				log.Printf("cloud-node connect localhost:%d ", daemonPort)
			}
		}
		for _, server := range servers {
			if ctx.Err() != nil {
				break
			}
			log.Printf("Access Server: %+v", server.Address())
			activeConnections++
			tunnel.Serve(ctx, keyring, server.Address(), host+":"+fmt.Sprint(port), serviceID)
			activeConnections--
		}
		sleep(ctx, reconnectDelay)
	}

	log.Printf("Service %d disconnected", serviceID)
	return nil
}

// registerNode retries until the node has a certificate. It returns false if
// ctx is cancelled first.
func registerNode(ctx context.Context, url, token string) (tunnel.Keyring, bool) {
	for ctx.Err() == nil {
		keyring, err := cloudapi.RegisterNode(url, token)
		if err == nil {
			return keyring, true
		}
		log.Printf("Failed to register node: %v", err)
		sleep(ctx, retryDelay)
	}
	return tunnel.Keyring{}, false
}
