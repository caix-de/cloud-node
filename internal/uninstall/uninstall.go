// Package uninstall removes the client from the local system.
package uninstall

import "fmt"

// Uninstall removes binary, configuration and services.
func Uninstall() {
	uninstallPlatform()
	fmt.Println("Uninstallation completed successfully.")
}
