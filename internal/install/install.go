// Package install installs the client as a node on the local system.
package install

import (
	"fmt"
	"log"

	"cloud-node/internal/cloudapi"
	"cloud-node/internal/config"
)

// Install sets up the node. args may contain "token" or else "name", "email"
// and "password", and optionally "devurl" and "no-systemd".
func Install(args map[string]string) error {
	token := args["token"]
	url := args["devurl"]
	if url != "" {
		log.Printf("Using custom URL: %s", url)
	} else {
		url = config.DefaultURL
	}

	noSystemd := args["no-systemd"] == "true"
	if noSystemd {
		log.Printf("Installation without systemd")
	}

	if token == "" {
		var err error
		token, err = cloudapi.RequestTunnelToken(url, args["name"], args["email"], args["password"])
		if err != nil {
			return fmt.Errorf("failed to create tunnel token: %v", err)
		}
	} else if !cloudapi.IsValidToken(url, token) {
		return fmt.Errorf("invalid token")
	}

	return installPlatform(token, url, noSystemd)
}
