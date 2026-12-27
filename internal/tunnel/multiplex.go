package tunnel

// The tunnel carries many TCP streams over one TLS connection. Every frame has
// an 8 byte header (stream ID and payload length, both big endian uint32)
// followed by the payload. A length of 0 closes the stream.

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"sync"
)

const (
	frameHeaderSize = 8
	readBufferSize  = 32 * 1024
)

type client struct {
	tunnelConn   net.Conn
	streams      map[uint32]net.Conn
	streamsMutex sync.Mutex
	writeMutex   sync.Mutex
	localAddress string
	serviceID    int
}

func newClient(tunnelConn net.Conn, localAddress string, serviceID int) *client {
	return &client{
		tunnelConn:   tunnelConn,
		streams:      make(map[uint32]net.Conn),
		localAddress: localAddress,
		serviceID:    serviceID,
	}
}

// Serve connects to an access server and forwards all incoming streams to
// localAddress. It returns when the tunnel is closed or ctx is cancelled.
func Serve(ctx context.Context, keyring Keyring, serverAddress, localAddress string, serviceID int) {
	log.Printf("Server: %s", serverAddress)
	log.Printf("Local target: %s", localAddress)
	log.Printf("Connecting to cloud-node at %s...", serverAddress)

	conn, err := dial(ctx, keyring, serverAddress, dialTimeout)
	if err != nil {
		log.Printf("Connection to cloud-node failed: %v", err)
		return
	}
	defer conn.Close()

	logTLSState(conn)
	if Debug {
		log.Printf("Forwarding requests to %s...", localAddress)
	}

	c := newClient(conn, localAddress, serviceID)
	c.serve(ctx)
}

// serve handles the tunnel and closes it together with all local connections.
func (c *client) serve(ctx context.Context) {
	stop := context.AfterFunc(ctx, func() { c.tunnelConn.Close() })
	defer stop()
	defer c.closeAllStreams()

	c.readFromTunnel()
}

func (c *client) closeAllStreams() {
	c.streamsMutex.Lock()
	defer c.streamsMutex.Unlock()
	for streamID, conn := range c.streams {
		conn.Close()
		delete(c.streams, streamID)
	}
}

// readFromTunnel dispatches incoming frames to the local connections.
func (c *client) readFromTunnel() {
	for {
		header := make([]byte, frameHeaderSize)
		if _, err := io.ReadFull(c.tunnelConn, header); err != nil {
			log.Printf("ServiceID: %d, tunnel closed: %v", c.serviceID, err)
			return
		}

		streamID := binary.BigEndian.Uint32(header[0:4])
		length := binary.BigEndian.Uint32(header[4:8])

		if length == 0 {
			if Debug {
				log.Printf("ServiceID: %d, stream %d closed by cloud-node", c.serviceID, streamID)
			}
			c.closeStream(streamID)
			continue
		}

		payload := make([]byte, length)
		if _, err := io.ReadFull(c.tunnelConn, payload); err != nil {
			log.Printf("Failed to read data: %v", err)
			return
		}

		c.streamsMutex.Lock()
		localConn, exists := c.streams[streamID]
		c.streamsMutex.Unlock()

		if !exists {
			var err error
			localConn, err = c.openStream(streamID)
			if err != nil {
				continue
			}
		}

		if _, err := localConn.Write(payload); err != nil {
			c.closeStream(streamID)
		}
	}
}

// openStream connects a new stream to the local target.
func (c *client) openStream(streamID uint32) (net.Conn, error) {
	localConn, err := net.Dial("tcp", c.localAddress)
	if err != nil {
		c.sendClose(streamID)
		if Debug {
			log.Printf("ServiceID: %d, stream %d: failed to connect to %s: %v", c.serviceID, streamID, c.localAddress, err)
		}
		return nil, err
	}

	c.streamsMutex.Lock()
	c.streams[streamID] = localConn
	c.streamsMutex.Unlock()

	if Debug {
		log.Printf("ServiceID: %d, stream %d: new connection to %s", c.serviceID, streamID, c.localAddress)
	}
	go c.readFromLocal(streamID, localConn)
	return localConn, nil
}

func (c *client) closeStream(streamID uint32) {
	c.streamsMutex.Lock()
	conn, exists := c.streams[streamID]
	if exists {
		delete(c.streams, streamID)
	}
	c.streamsMutex.Unlock()

	if exists {
		conn.Close()
		c.sendClose(streamID)
		if Debug {
			log.Printf("Stream %d: connection closed", streamID)
		}
	}
}

// readFromLocal forwards data from a local connection into the tunnel.
func (c *client) readFromLocal(streamID uint32, localConn net.Conn) {
	defer c.closeStream(streamID)

	buffer := make([]byte, readBufferSize)
	for {
		n, err := localConn.Read(buffer)
		if err != nil {
			expected := err == io.EOF || errors.Is(err, net.ErrClosed) || errors.Is(err, os.ErrClosed)
			if !expected && Debug {
				log.Printf("ServiceID: %d, stream %d: failed to read from local connection: %v", c.serviceID, streamID, err)
			}
			return
		}

		if n > 0 {
			if err := c.sendData(streamID, buffer[:n]); err != nil {
				if Debug {
					log.Printf("ServiceID: %d, stream %d: failed to send: %v", c.serviceID, streamID, err)
				}
				return
			}
		}
	}
}

// encodeFrame builds a frame. An empty payload yields a close frame.
func encodeFrame(streamID uint32, payload []byte) []byte {
	frame := make([]byte, frameHeaderSize+len(payload))
	binary.BigEndian.PutUint32(frame[0:4], streamID)
	binary.BigEndian.PutUint32(frame[4:8], uint32(len(payload)))
	copy(frame[frameHeaderSize:], payload)
	return frame
}

// sendData writes one frame with a single Write call.
func (c *client) sendData(streamID uint32, payload []byte) error {
	frame := encodeFrame(streamID, payload)

	c.writeMutex.Lock()
	defer c.writeMutex.Unlock()
	_, err := c.tunnelConn.Write(frame)
	return err
}

func (c *client) sendClose(streamID uint32) {
	c.sendData(streamID, nil)
}
