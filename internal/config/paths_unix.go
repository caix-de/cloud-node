//go:build !windows

package config

// Installation paths. They are variables so that tests can redirect them.
var (
	Dir        = "/usr/local/etc/cloud-node/"
	File       = "/usr/local/etc/cloud-node/config.json"
	BinaryFile = "/usr/local/bin/cloud-node"
	UpdateFile = "/usr/local/bin/.cloud-node.tmp" // download target of updates
)
