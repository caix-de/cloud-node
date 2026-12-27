//go:build windows

package update

import "log"

func preUpdateHook(path string) {}

func postUpdateHook(version string) {
	log.Printf("Update completed %s. Please restart the application to apply the update.", version)
}
