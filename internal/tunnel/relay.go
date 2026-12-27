package tunnel

import (
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// heartbeatInterval controls read deadlines; RDP expects activity about every 5s.
const heartbeatInterval = 5 * time.Second

// connectionPair tracks the state of both sides of a relay.
type connectionPair struct {
	clientActive atomic.Bool
	serverActive atomic.Bool
	clientConn   net.Conn
	serverConn   net.Conn
	closeOnce    sync.Once
}

func newConnectionPair(clientConn, serverConn net.Conn) *connectionPair {
	p := &connectionPair{clientConn: clientConn, serverConn: serverConn}
	p.clientActive.Store(true)
	p.serverActive.Store(true)
	return p
}

func (p *connectionPair) close() {
	p.closeOnce.Do(func() {
		p.clientConn.Close()
		p.serverConn.Close()
		p.clientActive.Store(false)
		p.serverActive.Store(false)
	})
}

func (p *connectionPair) bothActive() bool {
	return p.clientActive.Load() && p.serverActive.Load()
}

type direction int

const (
	clientToServer direction = iota
	serverToClient
)

func (d direction) String() string {
	if d == serverToClient {
		return "Server→Client"
	}
	return "Client→Server"
}

// relay copies data between both connections until both directions have ended.
func relay(clientConn, serverConn net.Conn) {
	log.Printf("[RELAY] New connection: %s <-> %s", clientConn.RemoteAddr(), serverConn.RemoteAddr())

	pair := newConnectionPair(clientConn, serverConn)
	defer pair.close()

	if tcpConn, ok := clientConn.(*net.TCPConn); ok {
		tuneTCP(tcpConn)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		copyDirection(pair, clientConn, serverConn, clientToServer)
	}()
	go func() {
		defer wg.Done()
		copyDirection(pair, serverConn, clientConn, serverToClient)
	}()
	wg.Wait()

	log.Printf("[RELAY] Connection ended: %s <-> %s", clientConn.RemoteAddr(), serverConn.RemoteAddr())
}

// copyDirection copies data from src to dst.
func copyDirection(pair *connectionPair, src, dst net.Conn, dir direction) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[PANIC] Relay %v recovered: %v", dir, r)
		}
	}()

	log.Printf("[RELAY] %s: started", dir)

	buffer := make([]byte, readBufferSize)
	var lastActivity time.Time

	heartbeat := time.NewTicker(heartbeatInterval)
	defer heartbeat.Stop()

	for {
		if !pair.bothActive() {
			log.Printf("[RELAY] %s: finished (one side is inactive)", dir)
			return
		}

		src.SetReadDeadline(time.Now().Add(heartbeatInterval + 5*time.Second))
		n, err := src.Read(buffer)

		if n > 0 {
			lastActivity = time.Now()
			dst.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, writeErr := dst.Write(buffer[:n]); writeErr != nil {
				log.Printf("[ERROR] %s: write failed: %v", dir, writeErr)
				pair.close()
				return
			}
		}

		if err != nil {
			if err == io.EOF {
				log.Printf("[INFO] %s: source closed (EOF)", dir)
				if dir == clientToServer {
					pair.serverActive.Store(false)
				} else {
					pair.clientActive.Store(false)
				}
				// Half-close if supported
				if halfCloser, ok := dst.(interface{ CloseWrite() error }); ok {
					halfCloser.CloseWrite()
				}
				return
			}

			// Idle connections are kept open.
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}

			if strings.Contains(err.Error(), "use of closed") || strings.Contains(err.Error(), "closed network") {
				log.Printf("[INFO] %s: connection closed", dir)
			} else {
				log.Printf("[ERROR] %s: read error: %v", dir, err)
			}
			pair.close()
			return
		}

		select {
		case <-heartbeat.C:
			if time.Since(lastActivity) > heartbeatInterval*2 {
				log.Printf("[DEBUG] %s: heartbeat check (last activity: %v ago)", dir, time.Since(lastActivity))
			}
		default:
		}
	}
}
