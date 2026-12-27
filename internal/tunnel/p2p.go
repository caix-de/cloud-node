package tunnel

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

// ListenP2P opens a local port and relays accepted connections to the access
// server. The process exits when a relay ends.
func ListenP2P(keyring Keyring, serverAddress string, localPort int) {
	log.Printf("Server: %s", serverAddress)

	// No dial timeout here.
	conn, err := dial(context.Background(), keyring, serverAddress, 0)
	if err != nil {
		log.Printf("[ERROR] Server connection failed: %v", err)
		return
	}
	defer conn.Close()

	if tcpConn, ok := conn.NetConn().(*net.TCPConn); ok {
		tuneTCP(tcpConn)
	}

	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", localPort))
	if err != nil {
		log.Printf("[ERROR] Failed to open port: %v", err)
		return
	}
	defer listener.Close()

	log.Printf("[INFO] Waiting for connections (port %d)...", localPort)

	for {
		localConn, err := listener.Accept()
		if err != nil {
			if strings.Contains(err.Error(), "closed") {
				return
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}

		log.Printf("[INFO] Client connected: %s", localConn.RemoteAddr())

		go func() {
			relay(localConn, conn)
			os.Exit(0)
		}()
	}
}

// tuneTCP disables Nagle's algorithm (important for RDP) and enables keep-alive.
func tuneTCP(conn *net.TCPConn) {
	conn.SetNoDelay(true)
	conn.SetKeepAlive(true)
	conn.SetKeepAlivePeriod(10 * time.Second)
}
