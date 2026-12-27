package tunnel

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestRelayCopiesBothDirections(t *testing.T) {
	clientEnd, clientSide := net.Pipe()
	serverSide, serverEnd := net.Pipe()
	clientEnd.SetDeadline(time.Now().Add(5 * time.Second))
	serverEnd.SetDeadline(time.Now().Add(5 * time.Second))

	done := make(chan struct{})
	go func() {
		defer close(done)
		relay(clientSide, serverSide)
	}()

	send := func(from, to net.Conn, message string) {
		t.Helper()
		if _, err := from.Write([]byte(message)); err != nil {
			t.Fatal(err)
		}
		buffer := make([]byte, len(message))
		if _, err := io.ReadFull(to, buffer); err != nil || string(buffer) != message {
			t.Fatalf("received %q, %v", buffer, err)
		}
	}
	send(clientEnd, serverEnd, "request")
	send(serverEnd, clientEnd, "response")

	clientEnd.Close()
	serverEnd.Close()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("relay did not end")
	}
}
