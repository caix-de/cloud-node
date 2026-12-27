package tunnel

import (
	"bytes"
	"context"
	"io"
	"net"
	"testing"
	"time"
)

// startEcho starts a local target which returns everything it receives.
func startEcho(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				io.Copy(conn, conn)
			}()
		}
	}()
	return listener.Addr().String()
}

// startClient runs the multiplexer and returns the remote end of its tunnel.
func startClient(t *testing.T, target string) net.Conn {
	t.Helper()
	local, remote := net.Pipe()
	remote.SetDeadline(time.Now().Add(5 * time.Second))
	done := make(chan struct{})
	go func() {
		defer close(done)
		newClient(local, target, 1).readFromTunnel()
	}()
	t.Cleanup(func() {
		remote.Close()
		<-done
	})
	return remote
}

func expectFrame(t *testing.T, conn net.Conn, want []byte) {
	t.Helper()
	got := make([]byte, len(want))
	if _, err := io.ReadFull(conn, got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("frame %v, want %v", got, want)
	}
}

func TestEncodeFrame(t *testing.T) {
	want := []byte{0, 0, 1, 2, 0, 0, 0, 2, 'h', 'i'}
	if got := encodeFrame(258, []byte("hi")); !bytes.Equal(got, want) {
		t.Errorf("encodeFrame = %v, want %v", got, want)
	}
}

func TestStreamsAreForwardedSeparately(t *testing.T) {
	tunnelEnd := startClient(t, startEcho(t))

	for streamID, payload := range []string{"first", "second"} {
		frame := encodeFrame(uint32(streamID), []byte(payload))
		if _, err := tunnelEnd.Write(frame); err != nil {
			t.Fatal(err)
		}
		expectFrame(t, tunnelEnd, frame)
	}

	// Closing a stream is confirmed with a close frame.
	closeFrame := encodeFrame(0, nil)
	if _, err := tunnelEnd.Write(closeFrame); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, tunnelEnd, closeFrame)
}

func TestUnreachableTargetClosesStream(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	target := listener.Addr().String()
	listener.Close()

	tunnelEnd := startClient(t, target)
	if _, err := tunnelEnd.Write(encodeFrame(5, []byte("x"))); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, tunnelEnd, encodeFrame(5, nil))
}

func TestCancelClosesTunnelAndStreams(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	local, tunnelEnd := net.Pipe()
	defer tunnelEnd.Close()
	tunnelEnd.SetDeadline(time.Now().Add(5 * time.Second))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		newClient(local, listener.Addr().String(), 1).serve(ctx)
	}()

	if _, err := tunnelEnd.Write(encodeFrame(1, []byte("x"))); err != nil {
		t.Fatal(err)
	}
	target, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	target.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.ReadFull(target, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}

	cancel()
	// Drain possible close frames so that the client is not blocked.
	go io.Copy(io.Discard, tunnelEnd)

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not return")
	}
	if _, err := target.Read(make([]byte, 1)); err != io.EOF {
		t.Errorf("local connection is still open: %v", err)
	}
}
