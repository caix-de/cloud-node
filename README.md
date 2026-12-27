# Cloud Node

Command line client and node agent for Cloud Node, written in Go.

## Build

```bash
go build -o cloud-node .
go test ./...
```

Set the version at build time with
`-ldflags "-X cloud-node/internal/version.version=1.2.3"`.

## Usage

```bash
# Install this machine as a node (as root)
./cloud-node install <token>
./cloud-node install                 # create a token interactively
./cloud-node uninstall

# Manage the running daemon
cloud-node status
cloud-node update
cloud-node stop
cloud-node version

# Expose a host through a service
cloud-node connect -h <host> -p <port> -s <service-id>
cloud-node disconnect -s <service-id>

# Connect to a service as a client
cloud-node connect ssh -s <service>
cloud-node connect p2p -p <local-port> -s <service>

cloud-node help
```

To use it with SSH, add this to `.ssh/config`:

```
Host myservice
  ProxyCommand cloud-node connect ssh -s %h
```

## How it works

Without arguments, `cloud-node` runs as a daemon: it takes an exclusive lock,
listens on a random port on `127.0.0.1`, writes that port to the lock file
(`/run/cloud-node`, on Windows `%LOCALAPPDATA%\cloud-node\cloud-node.lock`) and
keeps a tunnel to the access servers open. That tunnel forwards to the local API.

With arguments, `cloud-node` sends the command to the daemon and starts it first
if necessary. `install`, `uninstall`, `connect ssh` and `connect p2p` run
without the daemon.

### Before you get started

Before you use cloud-node, you'll need to complete a few steps in the 
https://cloud.caix.de dashboard: you need to add a service to your account.

### Local API

- `POST /api` with `{"command": "status", "args": {}}` returns
  `{"success": true, "message": "...", "data": "..."}`
- `GET /health` returns `OK`

### Configuration

| File | Content |
|------|---------|
| `/usr/local/etc/cloud-node/config.json` (Windows: `%LOCALAPPDATA%\cloud-node\config.json`) | node `token`, optional `devurl` |
| `~/.config/cloud-node/config.json` | client `apikey` |

## Source layout

| Path | Content |
|------|---------|
| `main.go` | entry point |
| `internal/cli` | command line handling |
| `internal/daemon` | daemon, local API, health monitoring |
| `internal/ipc` | communication between CLI and daemon, lock file |
| `internal/cloudapi` | requests to the cloud server |
| `internal/tunnel` | TLS tunnel, stream multiplexing, SSH and P2P relay |
| `internal/config` | paths and configuration files |
| `internal/install`, `internal/uninstall`, `internal/update` | lifecycle of the installation |
| `internal/version` | client version |

## License

Licensed under the [Apache License 2.0](LICENSE).
