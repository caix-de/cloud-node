package daemon

import (
	"testing"

	"cloud-node/internal/ipc"
)

func TestDisconnectStopsForwarding(t *testing.T) {
	ctx, done := services.start(5)
	defer done()

	resp := handleCommand(ipc.Request{Command: "disconnect", Args: map[string]string{"service": "5"}})
	if !resp.Success || ctx.Err() == nil {
		t.Errorf("forwarding not stopped: %+v", resp)
	}
	if services.stop(5) {
		t.Error("service is still registered")
	}
}

func TestNewConnectionReplacesPrevious(t *testing.T) {
	first, firstDone := services.start(6)
	second, secondDone := services.start(6)
	defer secondDone()

	if first.Err() == nil || second.Err() != nil {
		t.Fatal("only the first forwarding must be cancelled")
	}
	// The end of the old forwarding must not remove the new one.
	firstDone()
	if !services.stop(6) {
		t.Error("new forwarding was removed")
	}
}
