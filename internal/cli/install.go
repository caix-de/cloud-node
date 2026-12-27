package cli

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"cloud-node/internal/install"

	"golang.org/x/term"
)

// runInstall installs the node and exits the process. Without a token it asks
// for the data needed to create one.
func runInstall(arguments []string) {
	args, err := parseInstallArgs(arguments)
	if err != nil {
		log.Fatal(err)
	}

	if args["token"] == "" {
		promptTunnelData(args)
	}

	if err := install.Install(args); err != nil {
		log.Fatalf("Install failed: %v", err)
	}
	log.Println("Installation successful")
	os.Exit(0)
}

func promptTunnelData(args map[string]string) {
	reader := bufio.NewReader(os.Stdin)
	args["name"] = promptLine(reader, "Tunnel name: ")
	args["email"] = promptLine(reader, "User (e-mail): ")

	fmt.Fprint(os.Stderr, "Password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		log.Fatalf("Could not read password: %v", err)
	}
	args["password"] = string(password)
}

func promptLine(reader *bufio.Reader, prompt string) string {
	fmt.Fprint(os.Stderr, prompt)
	value, err := reader.ReadString('\n')
	if err != nil && len(value) == 0 {
		log.Fatalf("Could not read input: %v", err)
	}
	return strings.TrimSpace(value)
}
