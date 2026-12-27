// Package version holds the client version.
package version

// version is overridden at build time with
// -ldflags "-X cloud-node/internal/version.version=x.y.z"
var version = "1.0.34"

// Get returns the client version.
func Get() string {
	return version
}
