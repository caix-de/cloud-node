// Package ipc implements the communication between the command line interface
// and the local daemon.
package ipc

// Request is a command sent to the local daemon.
type Request struct {
	Command string            `json:"command"`
	Args    map[string]string `json:"args"`
}

// Response is the daemon's answer to a Request.
type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    string `json:"data,omitempty"`
}
