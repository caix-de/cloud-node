// Command cloud-node is the Cloud Node client. Without arguments it runs as a
// background daemon; with arguments it acts as the command line interface.
package main

import (
	"os"

	"cloud-node/internal/cli"
	"cloud-node/internal/daemon"
)

func main() {
	if len(os.Args) == 1 {
		daemon.Run()
		return
	}
	cli.Run(os.Args)
}
