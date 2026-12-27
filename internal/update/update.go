// Package update replaces the installed binary with a newer release.
package update

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"cloud-node/internal/config"
	"cloud-node/internal/ipc"
)

var (
	metadataClient = &http.Client{Timeout: 15 * time.Second}
	downloadClient = &http.Client{Timeout: 10 * time.Minute}
)

// release describes the latest release as published in version.json.
type release struct {
	Version     string `json:"version"`
	DownloadURL string `json:"download_url"`
	Checksum    string `json:"checksum"`
}

// Run installs the latest release if it is newer than currentVersion.
func Run(currentVersion string) ipc.Response {
	baseURL, err := config.URL()
	if err != nil {
		return failure("Failed to fetch server url: " + err.Error())
	}

	latest, err := fetchRelease(baseURL + "/cloud-node/" + runtime.GOOS + "/" + runtime.GOARCH + "/version.json")
	if err != nil {
		return failure("Failed to fetch version info: " + err.Error())
	}

	log.Println("Current version:", currentVersion, "Latest version:", latest.Version)
	newer, err := isNewer(latest.Version, currentVersion)
	if err != nil {
		return failure("Failed to compare versions: " + err.Error())
	}
	if !newer {
		return success("System updated successfully")
	}

	if err := installRelease(latest); err != nil {
		return failure(err.Error())
	}
	return success("Updated to version " + latest.Version)
}

func success(data string) ipc.Response {
	return ipc.Response{Success: true, Message: "Update completed", Data: data}
}

func failure(message string) ipc.Response {
	return ipc.Response{Success: false, Message: message}
}

// isNewer reports whether the dotted numeric version candidate is higher than
// current. Missing parts count as zero.
func isNewer(candidate, current string) (bool, error) {
	candidateParts, err := parseVersion(candidate)
	if err != nil {
		return false, err
	}
	currentParts, err := parseVersion(current)
	if err != nil {
		return false, err
	}

	for i := 0; i < max(len(candidateParts), len(currentParts)); i++ {
		var a, b uint64
		if i < len(candidateParts) {
			a = candidateParts[i]
		}
		if i < len(currentParts) {
			b = currentParts[i]
		}
		if a != b {
			return a > b, nil
		}
	}
	return false, nil
}

func parseVersion(version string) ([]uint64, error) {
	var parts []uint64
	for _, text := range strings.Split(version, ".") {
		number, err := strconv.ParseUint(text, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid version %q", version)
		}
		parts = append(parts, number)
	}
	return parts, nil
}

func fetchRelease(url string) (release, error) {
	resp, err := metadataClient.Get(url)
	if err != nil {
		return release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return release{}, fmt.Errorf("server returned %s", resp.Status)
	}

	var info release
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return release{}, err
	}
	return info, nil
}

// installRelease downloads, verifies and activates a release.
func installRelease(latest release) error {
	if err := download(latest.DownloadURL, config.UpdateFile); err != nil {
		return err
	}

	if err := verifyChecksum(config.UpdateFile, latest.Checksum); err != nil {
		os.Remove(config.UpdateFile)
		return err
	}

	preUpdateHook(config.UpdateFile)

	if err := os.Rename(config.UpdateFile, config.BinaryFile); err != nil {
		return fmt.Errorf("Failed to replace binary: %w", err)
	}

	postUpdateHook(latest.Version)
	return nil
}

func download(url, target string) error {
	resp, err := downloadClient.Get(url)
	if err != nil {
		return fmt.Errorf("Failed to download update: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Failed to download update: server returned %s", resp.Status)
	}

	file, err := os.Create(target)
	if err != nil {
		return fmt.Errorf("Failed to create file: %w", err)
	}
	defer file.Close()

	if _, err := io.Copy(file, resp.Body); err != nil {
		os.Remove(target)
		return fmt.Errorf("Failed to save update: %w", err)
	}
	return nil
}

// verifyChecksum checks the hex encoded SHA-256 checksum of a file.
func verifyChecksum(path, expected string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("Failed to read update for checksum: %w", err)
	}

	sum := sha256.Sum256(data)
	if actual := hex.EncodeToString(sum[:]); actual != expected {
		return fmt.Errorf("Checksum mismatch: expected %s, got %s", expected, actual)
	}
	return nil
}
