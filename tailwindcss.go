package tailwindcss

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

const (
	// LatestVersion is a special version value that resolves to the latest
	// published Tailwind CSS release
	LatestVersion = "latest"

	// repo is the GitHub repository that publishes the Tailwind CSS standalone CLI
	repo = "tailwindlabs/tailwindcss"

	// BaseDownloadURL is the GitHub releases URL for Tailwind CSS
	BaseDownloadURL = "https://github.com/" + repo + "/releases/download"
)

// versionPattern matches a normalized version such as v4.3.5 or v4.0.0-beta.1
var versionPattern = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?$`)

// fetchLatestVersion looks up the latest published version. It is a variable so
// tests can replace it and avoid network access.
var fetchLatestVersion = latestVersion

// platformMapping maps Go's runtime.GOOS/GOARCH to Tailwind's release filenames
var platformMapping = map[string]string{
	"darwin/arm64":  "tailwindcss-macos-arm64",
	"darwin/amd64":  "tailwindcss-macos-x64",
	"windows/amd64": "tailwindcss-windows-x64.exe",
	"linux/amd64":   "tailwindcss-linux-x64",
	"linux/arm64":   "tailwindcss-linux-arm64",
	"linux/arm":     "tailwindcss-linux-armv7",
}

// latestVersion returns the tag of the latest Tailwind CSS release on GitHub (e.g. "v4.3.3")
func latestVersion() (string, error) {
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // stop at the first redirect
		},
	}

	resp, err := client.Get(fmt.Sprintf("https://github.com/%s/releases/latest", repo))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	loc := resp.Header.Get("Location")
	if loc == "" {
		return "", errors.New("no redirect returned for latest release")
	}

	// loc looks like: https://github.com/tailwindlabs/tailwindcss/releases/tag/v4.3.3
	version := loc[strings.LastIndex(loc, "/")+1:]
	if version == "" {
		return "", fmt.Errorf("could not parse version out of %q", loc)
	}
	return version, nil
}

// NormalizeVersion validates a version string and returns it with a "v" prefix.
// Both "4.3.5" and "v4.3.5" are accepted and return "v4.3.5".
func NormalizeVersion(version string) (string, error) {
	v := strings.TrimSpace(version)
	if v == "" {
		return "", errors.New("version must not be empty")
	}
	if !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	if !versionPattern.MatchString(v) {
		return "", fmt.Errorf("invalid Tailwind CSS version %q (expected something like 4.3.5 or v4.3.5)", version)
	}
	return v, nil
}

// compareVersions compares two normalized versions following semver precedence.
// It returns -1 if a < b, 0 if a == b and 1 if a > b.
func compareVersions(a, b string) int {
	ma := versionPattern.FindStringSubmatch(a)
	mb := versionPattern.FindStringSubmatch(b)
	if ma == nil || mb == nil {
		return strings.Compare(a, b)
	}

	for i := 1; i <= 3; i++ {
		if c := compareNumeric(ma[i], mb[i]); c != 0 {
			return c
		}
	}

	return comparePrerelease(ma[4], mb[4])
}

// compareNumeric compares two strings of digits by numeric value
func compareNumeric(a, b string) int {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

// comparePrerelease compares semver pre-release identifiers. A version without a
// pre-release (a == "") ranks higher than one with a pre-release.
func comparePrerelease(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}

	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		_, errA := strconv.ParseUint(pa[i], 10, 64)
		_, errB := strconv.ParseUint(pb[i], 10, 64)
		numA, numB := errA == nil, errB == nil

		var c int
		switch {
		case numA && numB:
			c = compareNumeric(pa[i], pb[i])
		case numA:
			c = -1 // numeric identifiers rank lower than alphanumeric ones
		case numB:
			c = 1
		default:
			c = strings.Compare(pa[i], pb[i])
		}
		if c != 0 {
			return c
		}
	}

	switch {
	case len(pa) < len(pb):
		return -1
	case len(pa) > len(pb):
		return 1
	}
	return 0
}

// GetPlatformKey returns the platform key for the current system
func GetPlatformKey() string {
	return fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)
}

// GetBinaryFilename returns the Tailwind CSS binary filename for the current platform
func GetBinaryFilename() (string, error) {
	platformKey := GetPlatformKey()
	filename, ok := platformMapping[platformKey]
	if !ok {
		return "", fmt.Errorf("unsupported platform: %s", platformKey)
	}
	return filename, nil
}

// GetDownloadURL returns the full download URL of the given version for the current platform
func GetDownloadURL(version string) (string, error) {
	v, err := NormalizeVersion(version)
	if err != nil {
		return "", err
	}

	filename, err := GetBinaryFilename()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s/%s", BaseDownloadURL, v, filename), nil
}

// GetInstallDir returns the directory where Tailwind CSS versions are installed.
// It checks the TAILWIND_INSTALL_DIR environment variable first, then falls back to
// a directory within the user's home directory. Each version is installed in its
// own subdirectory named after the version (e.g. v4.3.5).
func GetInstallDir() (string, error) {
	// Check environment variable first
	if installDir := os.Getenv("TAILWIND_INSTALL_DIR"); installDir != "" {
		return installDir, nil
	}

	// Fall back to ~/.tailwindcss-go/bin
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}

	return filepath.Join(homeDir, ".tailwindcss-go", "bin"), nil
}

// GetVersionDir returns the directory where the given version is installed
// (e.g. ~/.tailwindcss-go/bin/v4.3.5)
func GetVersionDir(version string) (string, error) {
	v, err := NormalizeVersion(version)
	if err != nil {
		return "", err
	}

	installDir, err := GetInstallDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(installDir, v), nil
}

// GetExecutablePath returns the full path to the Tailwind CSS executable of the given version
func GetExecutablePath(version string) (string, error) {
	versionDir, err := GetVersionDir(version)
	if err != nil {
		return "", err
	}

	filename, err := GetBinaryFilename()
	if err != nil {
		return "", err
	}

	return filepath.Join(versionDir, filename), nil
}

// IsInstalled checks if the given Tailwind CSS version is already installed
func IsInstalled(version string) (bool, error) {
	execPath, err := GetExecutablePath(version)
	if err != nil {
		return false, err
	}

	info, err := os.Stat(execPath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	// Check if it's a regular file
	return info.Mode().IsRegular(), nil
}

// InstalledVersions returns the installed Tailwind CSS versions, sorted from
// oldest to newest
func InstalledVersions() ([]string, error) {
	installDir, err := GetInstallDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(installDir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read install directory: %w", err)
	}

	var versions []string
	for _, entry := range entries {
		if !entry.IsDir() || !versionPattern.MatchString(entry.Name()) {
			continue
		}
		installed, err := IsInstalled(entry.Name())
		if err != nil {
			return nil, err
		}
		if installed {
			versions = append(versions, entry.Name())
		}
	}

	sort.Slice(versions, func(i, j int) bool {
		return compareVersions(versions[i], versions[j]) < 0
	})
	return versions, nil
}

// LatestInstalledVersion returns the newest installed Tailwind CSS version, or an
// empty string if no version is installed
func LatestInstalledVersion() (string, error) {
	versions, err := InstalledVersions()
	if err != nil || len(versions) == 0 {
		return "", err
	}
	return versions[len(versions)-1], nil
}

// ResolveVersion decides which Tailwind CSS version to use:
//   - "latest" looks up the latest published version online
//   - any other non-empty version is validated and returned with a "v" prefix
//   - an empty version returns the newest installed version
//   - if no version is installed, the latest published version is looked up online
func ResolveVersion(version string) (string, error) {
	switch strings.TrimSpace(version) {
	case LatestVersion:
		return latestOnlineVersion()
	case "":
		// handled below
	default:
		return NormalizeVersion(version)
	}

	installed, err := LatestInstalledVersion()
	if err != nil {
		return "", err
	}
	if installed != "" {
		return installed, nil
	}

	return latestOnlineVersion()
}

// latestOnlineVersion looks up the latest published version and normalizes it
func latestOnlineVersion() (string, error) {
	latest, err := fetchLatestVersion()
	if err != nil {
		return "", fmt.Errorf("failed to look up the latest Tailwind CSS version: %w", err)
	}
	return NormalizeVersion(latest)
}

// DownloadBinary downloads the given Tailwind CSS version for the current platform to destPath.
// It returns an error if the version does not exist.
func DownloadBinary(version, destPath string) error {
	v, err := NormalizeVersion(version)
	if err != nil {
		return err
	}

	downloadURL, err := GetDownloadURL(v)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Downloading Tailwind CSS %s from %s...\n", v, downloadURL)

	// Create HTTP request
	resp, err := http.Get(downloadURL)
	if err != nil {
		return fmt.Errorf("failed to download binary: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("Tailwind CSS version %s does not exist (nothing found at %s)", v, downloadURL)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download binary: HTTP %d", resp.StatusCode)
	}

	// Create destination directory if it doesn't exist
	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("failed to create install directory: %w", err)
	}

	// Create temporary file
	tmpFile, err := os.CreateTemp(destDir, "tailwindcss-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath) // Clean up temp file if we fail

	// Copy downloaded content to temporary file
	_, err = io.Copy(tmpFile, resp.Body)
	tmpFile.Close()
	if err != nil {
		return fmt.Errorf("failed to write binary: %w", err)
	}

	// Make the binary executable
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return fmt.Errorf("failed to make binary executable: %w", err)
	}

	// Move temporary file to final destination
	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("failed to move binary to final location: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Successfully installed Tailwind CSS %s to %s\n", v, destPath)
	return nil
}

// Install downloads and installs the given Tailwind CSS version if it's not already
// installed. An empty version is resolved with ResolveVersion.
func Install(version string) error {
	v, err := ResolveVersion(version)
	if err != nil {
		return err
	}

	installed, err := IsInstalled(v)
	if err != nil {
		return err
	}
	if installed {
		return nil
	}

	execPath, err := GetExecutablePath(v)
	if err != nil {
		return err
	}

	return DownloadBinary(v, execPath)
}

// Executable returns the path to the Tailwind CSS executable of the given version,
// installing it if necessary. An empty version uses the newest installed version,
// or installs the latest published version if none is installed. "latest" always
// uses the latest published version, installing it if it isn't installed yet.
func Executable(version string) (string, error) {
	v, err := ResolveVersion(version)
	if err != nil {
		return "", err
	}

	if err := Install(v); err != nil {
		return "", err
	}

	return GetExecutablePath(v)
}
