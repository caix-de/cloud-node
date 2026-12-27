// Package cli implements the command line interface.
package cli

import (
	"fmt"
	"log"
	"os"

	"cloud-node/internal/ipc"
	"cloud-node/internal/uninstall"
	"cloud-node/internal/version"
)

// Run executes the command given in args (args[0] is the program name).
// Some commands run locally, all others are sent to the daemon.
func Run(args []string) {
	runLocalCommand(args)
	// The result is not needed; the call releases a lock that is no longer served.
	ipc.IsDaemonRunning()
	runDaemonCommand(args)
}

// runLocalCommand handles commands that do not need the daemon. It exits the
// process if the command was handled.
func runLocalCommand(args []string) {
	switch args[1] {
	case "install":
		runInstall(args[2:])
	case "uninstall":
		uninstall.Uninstall()
		os.Exit(0)
	case "connect":
		runClientConnect(args[2:])
	case "version", "--version", "-v":
		if !ipc.IsDaemonRunning() {
			fmt.Printf("Client Version: %s\n", version.Get())
			os.Exit(0)
		}
	case "help", "--help", "-h":
		if !ipc.IsDaemonRunning() {
			fmt.Printf("%s\n", ipc.HelpText)
			os.Exit(0)
		}
	}
}

// runClientConnect handles "connect ssh" and "connect p2p". Other forms of
// "connect" are left to the daemon.
func runClientConnect(arguments []string) {
	if len(arguments) == 0 || (arguments[0] != "ssh" && arguments[0] != "p2p") {
		return
	}

	options, err := parseClientConnect(arguments[0], arguments[1:])
	if err != nil {
		log.Fatal(err)
	}
	if arguments[0] == "ssh" {
		connectSSH(options.service)
	} else {
		connectP2P(options.port, options.service)
	}
	os.Exit(0)
}

// runDaemonCommand sends the command to the daemon, starting it if necessary.
func runDaemonCommand(args []string) {
	// Parse first, so that wrong arguments do not start the daemon.
	req, err := parseRequest(args[1:])
	if err != nil {
		log.Fatal(err)
	}

	port, err := ipc.ReadPortFromLockFile()
	if err != nil {
		ipc.StartDaemon()
		port, err = ipc.WaitForDaemon()
		if err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}

	resp, err := ipc.Send(port, req)
	if err != nil {
		log.Fatalf("API call failed: %v", err)
	}

	if !resp.Success {
		fmt.Fprintf(os.Stderr, "Error: %s\n", resp.Message)
		os.Exit(1)
	}
	fmt.Println(resp.Data)
}
