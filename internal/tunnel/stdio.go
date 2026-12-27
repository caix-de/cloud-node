package tunnel

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"sync"
)

// ConnectStdio pipes stdin and stdout through the tunnel, e.g. for use as an
// SSH ProxyCommand.
func ConnectStdio(keyring Keyring, serverAddress string) {
	log.Printf("Server: %s", serverAddress)
	log.Printf("Connecting to cloud-node at %s...", serverAddress)

	conn, err := dial(context.Background(), keyring, serverAddress, dialTimeout)
	if err != nil {
		log.Printf("Connection to cloud-node failed: %v", err)
		return
	}
	defer conn.Close()

	logTLSState(conn)
	if Debug {
		log.Printf("Forwarding requests to STDIN...")
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		if _, err := io.Copy(conn, os.Stdin); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to copy stdin->TCP: %v\n", err)
		}
		conn.CloseWrite()
	}()

	go func() {
		defer wg.Done()
		if _, err := io.Copy(os.Stdout, conn); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to copy TCP->stdout: %v\n", err)
		}
	}()

	wg.Wait()
}
