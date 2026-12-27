package ipc

// HelpText is the command line help, shown by both the CLI and the daemon.
const HelpText = `Cloud Node - Command Line Tool

Usage:
  cloud-node <command> [options]

Commands:
  install [token]               Install with a token, or create one interactively
  uninstall                     Uninstall the application and remove config files
  update                        Update the system
  status                        Show current status
  connect ssh -s <service>      Connect via SSH to service
  connect p2p -p <port> -s <service>
                                Connect via P2P to service
  connect -h <host> -p <port> -s <service>
                                Connect to custom host for service
  disconnect -s <service>       Disconnect service by ID
  stop                          Stop the cloud-node server
  version                       Show version information
  help                          Show this help message

Install options:
  --no-systemd                  Install without systemd service and timer
  --devurl <url>                Use a different cloud server

If no token is provided, cloud-node asks for the tunnel name, user e-mail,
and password (entered without displaying it).

Examples:
  cloud-node install abc123-567def-ghi890 --no-systemd --devurl https://cloud.caix.de
  cloud-node update
  cloud-node status
  cloud-node connect ssh -s myservice
  cloud-node connect p2p -p 2222 -s myservice
  cloud-node stop

Example of .ssh/config for SSH connection:
  Host myservice
    ProxyCommand cloud-node connect ssh -s %h
`
