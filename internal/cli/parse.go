package cli

import (
	"flag"
	"fmt"
	"strings"

	"cloud-node/internal/ipc"
)

// parseRequest translates command line arguments (without the program name)
// into a daemon request.
func parseRequest(arguments []string) (ipc.Request, error) {
	if len(arguments) == 0 {
		return ipc.Request{Command: "help", Args: map[string]string{}}, nil
	}

	command := normalizeCommand(arguments[0])
	args := make(map[string]string)

	switch command {
	case "connect":
		if len(arguments) == 1 {
			return ipc.Request{}, fmt.Errorf("connect requires arguments, see \"cloud-node help\"")
		}
		flags := flag.NewFlagSet("connect", flag.ExitOnError)
		host := flags.String("h", "", "Host")
		port := flags.String("p", "", "Port")
		service := flags.String("s", "", "Service")
		flags.Parse(arguments[1:])

		if len(arguments) > 1 && arguments[1] == "ssh" {
			args["type"] = "ssh"
			// Parse again without "ssh"
			flags.Parse(arguments[2:])
		}

		if *host != "" {
			args["host"] = *host
		}
		if *port != "" {
			args["port"] = *port
		}
		if *service != "" {
			args["service"] = *service
		}
	case "disconnect":
		flags := flag.NewFlagSet("disconnect", flag.ExitOnError)
		service := flags.String("s", "", "Service ID")
		flags.Parse(arguments[1:])
		if *service != "" {
			args["service"] = *service
		} else if len(arguments) >= 2 {
			args["service"] = arguments[1]
		}
	case "update", "status", "help", "version", "stop":
		// No additional arguments
	default:
		return ipc.Request{}, fmt.Errorf("Unknown command: %s", command)
	}

	return ipc.Request{Command: command, Args: args}, nil
}

// normalizeCommand resolves the aliases of commands.
func normalizeCommand(command string) string {
	switch command {
	case "--version", "-v":
		return "version"
	case "--help", "-h":
		return "help"
	}
	return command
}

type clientConnectOptions struct {
	service string
	port    string
}

// parseClientConnect parses the flags of "connect ssh" and "connect p2p".
func parseClientConnect(mode string, arguments []string) (clientConnectOptions, error) {
	var options clientConnectOptions
	flags := flag.NewFlagSet("connect "+mode, flag.ContinueOnError)
	flags.StringVar(&options.service, "s", "", "Service")
	if mode == "p2p" {
		flags.StringVar(&options.port, "p", "", "Local port")
	}
	if err := flags.Parse(arguments); err != nil {
		return options, err
	}

	if flags.NArg() > 0 {
		return options, fmt.Errorf("unexpected argument: %s", flags.Arg(0))
	}
	if options.service == "" {
		return options, fmt.Errorf("service required (-s flag)")
	}
	if mode == "p2p" && options.port == "" {
		return options, fmt.Errorf("port required (-p flag)")
	}
	return options, nil
}

// parseInstallArgs parses the arguments following "install".
func parseInstallArgs(arguments []string) (map[string]string, error) {
	args := make(map[string]string)

	for i := 0; i < len(arguments); i++ {
		argument := arguments[i]
		switch {
		case argument == "--devurl":
			if i+1 >= len(arguments) {
				return nil, fmt.Errorf("--devurl requires a URL")
			}
			i++
			args["devurl"] = arguments[i]
		case strings.HasPrefix(argument, "--devurl="):
			args["devurl"] = strings.TrimPrefix(argument, "--devurl=")
		case argument == "--no-systemd":
			args["no-systemd"] = "true"
		case strings.HasPrefix(argument, "-"):
			return nil, fmt.Errorf("Unknown install option: %s", argument)
		case args["token"] == "":
			args["token"] = argument
		default:
			return nil, fmt.Errorf("Unexpected install argument: %s", argument)
		}
	}

	return args, nil
}
