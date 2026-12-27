package daemon

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"cloud-node/internal/ipc"
	"cloud-node/internal/update"
	"cloud-node/internal/version"
)

func handleCommand(req ipc.Request) ipc.Response {
	if debug {
		log.Printf("Received command: \"%s\" with args: %+v", req.Command, req.Args)
	}
	switch req.Command {
	case "update":
		return update.Run(version.Get())
	case "status":
		return handleStatus()
	case "connect":
		return handleConnect(req.Args)
	case "disconnect":
		return handleDisconnect(req.Args)
	case "stop":
		return handleStop()
	case "help":
		return ipc.Response{Success: true, Message: "Help information", Data: ipc.HelpText}
	case "version":
		return ipc.Response{Success: true, Message: "Server Version: " + version.Get(), Data: version.Get()}
	default:
		log.Printf("Unknown command: %s", req.Command)
		return ipc.Response{Success: false, Message: "Unknown command"}
	}
}

// handleStop exits after a short delay so that the response can still be sent.
func handleStop() ipc.Response {
	go func() {
		time.Sleep(1 * time.Second)
		ipc.ReleaseLock()
		os.Exit(0)
	}()
	return ipc.Response{Success: true, Message: "Server stopping"}
}

func handleStatus() ipc.Response {
	status := fmt.Sprintf("System is running\nStarted: %s\nUptime: %s\nActive Connections: %d",
		startTime.Format("2006-01-02 15:04:05"),
		formatUptime(time.Since(startTime)),
		activeConnections)

	return ipc.Response{Success: true, Message: "Status retrieved", Data: status}
}

// formatUptime renders a duration, omitting leading units that are zero.
func formatUptime(uptime time.Duration) string {
	days := int(uptime.Hours() / 24)
	hours := int(uptime.Hours()) % 24
	minutes := int(uptime.Minutes()) % 60
	seconds := int(uptime.Seconds()) % 60

	switch {
	case days > 0:
		return fmt.Sprintf("%d days, %d hours, %d minutes, %d seconds", days, hours, minutes, seconds)
	case hours > 0:
		return fmt.Sprintf("%d hours, %d minutes, %d seconds", hours, minutes, seconds)
	case minutes > 0:
		return fmt.Sprintf("%d minutes, %d seconds", minutes, seconds)
	default:
		return fmt.Sprintf("%d seconds", seconds)
	}
}

func handleConnect(args map[string]string) ipc.Response {
	service := args["service"]
	if service == "" {
		return ipc.Response{Success: false, Message: "Service required (-s flag)"}
	}
	// TODO: look up the service ID by service name
	serviceID, err := strconv.Atoi(service)
	if err != nil {
		return ipc.Response{Success: false, Message: "Invalid service"}
	}

	if args["type"] == "ssh" {
		// TODO: implement SSH connections in the daemon
		return ipc.Response{
			Success: true,
			Message: fmt.Sprintf("SSH connection to service: %s", service),
			Data:    "Connected via SSH",
		}
	}

	host, hasHost := args["host"]
	if !hasHost {
		return ipc.Response{Success: false, Message: "Invalid connection parameters"}
	}

	port := args["port"]
	if port == "" {
		port = "22"
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		return ipc.Response{Success: false, Message: "Invalid port"}
	}

	// TODO: report connection errors to the caller without running into a timeout
	go forwardService(host, portNumber, serviceID)
	time.Sleep(2 * time.Second)

	return ipc.Response{
		Success: true,
		Message: fmt.Sprintf("Connecting to %s:%s for service: %s", host, port, service),
		Data:    "Connected",
	}
}

func handleDisconnect(args map[string]string) ipc.Response {
	service := args["service"]
	if service == "" {
		return ipc.Response{Success: false, Message: "Service ID required (-s flag)"}
	}

	serviceID, err := strconv.Atoi(service)
	if err != nil {
		return ipc.Response{Success: false, Message: "Invalid service ID"}
	}

	if !services.stop(serviceID) {
		return ipc.Response{Success: false, Message: fmt.Sprintf("Disconnect failed: no active connection for service %d", serviceID)}
	}

	return ipc.Response{Success: true, Message: fmt.Sprintf("Service %d disconnected", serviceID)}
}
