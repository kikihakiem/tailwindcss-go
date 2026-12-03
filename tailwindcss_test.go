package tailwindcss

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// testVersion is a known published Tailwind CSS version used by the tests
const testVersion = "v4.3.5"

// useTempInstallDir points TAILWIND_INSTALL_DIR at a fresh temporary directory
func useTempInstallDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TAILWIND_INSTALL_DIR", dir)
	return dir
}

// fakeInstall creates a fake binary for the given version in the install directory
func fakeInstall(t *testing.T, version string) string {
	t.Helper()
	execPath, err := GetExecutablePath(version)
	if err != nil {
		t.Fatalf("GetExecutablePath(%q) error = %v", version, err)
	}
	if err := os.MkdirAll(filepath.Dir(execPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(execPath, []byte("fake"), 0o755); err != nil {
		t.Fatal(err)
	}
	return execPath
}

// stubLatestVersion replaces the online lookup for the duration of the test
func stubLatestVersion(t *testing.T, version string, err error) *int {
	t.Helper()
	calls := 0
	orig := fetchLatestVersion
	fetchLatestVersion = func() (string, error) {
		calls++
		return version, err
	}
	t.Cleanup(func() { fetchLatestVersion = orig })
	return &calls
}

func TestGetPlatformKey(t *testing.T) {
	platformKey := GetPlatformKey()
	expected := runtime.GOOS + "/" + runtime.GOARCH

	if platformKey != expected {
		t.Errorf("GetPlatformKey() = %s; want %s", platformKey, expected)
	}
}

func TestGetBinaryFilename(t *testing.T) {
	filename, err := GetBinaryFilename()
	if err != nil {
		t.Fatalf("GetBinaryFilename() error = %v", err)
	}

	if filename == "" {
		t.Error("GetBinaryFilename() returned empty string")
	}

	// Check that the filename is in our platform mapping
	platformKey := GetPlatformKey()
	expectedFilename, ok := platformMapping[platformKey]
	if !ok {
		t.Skipf("Platform %s not supported, skipping test", platformKey)
	}

	if filename != expectedFilename {
		t.Errorf("GetBinaryFilename() = %s; want %s", filename, expectedFilename)
	}
}

func TestNormalizeVersion(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"4.3.5", "v4.3.5", false},
		{"v4.3.5", "v4.3.5", false},
		{" 4.3.5 ", "v4.3.5", false},
		{"4.0.0-beta.1", "v4.0.0-beta.1", false},
		{"", "", true},
		{"latest", "", true},
		{"4.1", "", true},
		{"vv4.3.5", "", true},
		{"../4.3.5", "", true},
	}

	for _, tt := range tests {
		got, err := NormalizeVersion(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("NormalizeVersion(%q) error = %v; wantErr %v", tt.in, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("NormalizeVersion(%q) = %q; want %q", tt.in, got, tt.want)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"v4.3.5", "v4.3.5", 0},
		{"v4.3.4", "v4.3.5", -1},
		{"v4.3.5", "v4.1.5", 1},
		{"v3.4.17", "v4.0.0", -1},
		{"v4.0.0-beta.1", "v4.0.0", -1},
		{"v4.0.0-beta.9", "v4.0.0-beta.10", -1},
		{"v4.0.0-alpha.1", "v4.0.0-beta.1", -1},
		{"v4.0.0-beta", "v4.0.0-beta.1", -1},
	}

	for _, tt := range tests {
		if got := compareVersions(tt.a, tt.b); got != tt.want {
			t.Errorf("compareVersions(%q, %q) = %d; want %d", tt.a, tt.b, got, tt.want)
		}
		if got := compareVersions(tt.b, tt.a); got != -tt.want {
			t.Errorf("compareVersions(%q, %q) = %d; want %d", tt.b, tt.a, got, -tt.want)
		}
	}
}

func TestGetDownloadURL(t *testing.T) {
	filename, err := GetBinaryFilename()
	if err != nil {
		t.Skipf("unsupported platform: %v", err)
	}

	for _, version := range []string{"4.3.5", "v4.3.5"} {
		url, err := GetDownloadURL(version)
		if err != nil {
			t.Fatalf("GetDownloadURL(%q) error = %v", version, err)
		}

		want := BaseDownloadURL + "/v4.3.5/" + filename
		if url != want {
			t.Errorf("GetDownloadURL(%q) = %s; want %s", version, url, want)
		}
	}

	if _, err := GetDownloadURL("nope"); err == nil {
		t.Error("GetDownloadURL(\"nope\") expected an error")
	}
}

func TestGetInstallDir(t *testing.T) {
	// Test default behavior
	t.Setenv("TAILWIND_INSTALL_DIR", "")
	installDir, err := GetInstallDir()
	if err != nil {
		t.Fatalf("GetInstallDir() error = %v", err)
	}

	if installDir == "" {
		t.Error("GetInstallDir() returned empty string")
	}

	// Test with environment variable
	customDir := "/tmp/custom-tailwind"
	t.Setenv("TAILWIND_INSTALL_DIR", customDir)

	installDir, err = GetInstallDir()
	if err != nil {
		t.Fatalf("GetInstallDir() with env var error = %v", err)
	}

	if installDir != customDir {
		t.Errorf("GetInstallDir() = %s; want %s", installDir, customDir)
	}
}

func TestGetExecutablePath(t *testing.T) {
	installDir := useTempInstallDir(t)
	filename, err := GetBinaryFilename()
	if err != nil {
		t.Skipf("unsupported platform: %v", err)
	}

	// With and without the "v" prefix the binary lives in a "v"-prefixed folder
	for _, version := range []string{"4.3.5", "v4.3.5"} {
		execPath, err := GetExecutablePath(version)
		if err != nil {
			t.Fatalf("GetExecutablePath(%q) error = %v", version, err)
		}

		want := filepath.Join(installDir, "v4.3.5", filename)
		if execPath != want {
			t.Errorf("GetExecutablePath(%q) = %s; want %s", version, execPath, want)
		}
	}
}

func TestIsInstalled(t *testing.T) {
	useTempInstallDir(t)

	installed, err := IsInstalled(testVersion)
	if err != nil {
		t.Fatalf("IsInstalled() error = %v", err)
	}
	if installed {
		t.Error("IsInstalled() = true in an empty install dir; want false")
	}

	fakeInstall(t, testVersion)

	installed, err = IsInstalled("4.3.5")
	if err != nil {
		t.Fatalf("IsInstalled() error = %v", err)
	}
	if !installed {
		t.Error("IsInstalled() = false after installing; want true")
	}
}

func TestInstalledVersions(t *testing.T) {
	installDir := useTempInstallDir(t)

	versions, err := InstalledVersions()
	if err != nil {
		t.Fatalf("InstalledVersions() error = %v", err)
	}
	if len(versions) != 0 {
		t.Errorf("InstalledVersions() = %v; want none", versions)
	}

	for _, v := range []string{"v4.1.9", "v4.3.5", "v3.4.17", "v4.5.0-beta.1"} {
		fakeInstall(t, v)
	}
	// Folders that should be ignored: empty version folder and a non-version folder
	if err := os.MkdirAll(filepath.Join(installDir, "v9.9.9"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(installDir, "other"), 0o755); err != nil {
		t.Fatal(err)
	}

	versions, err = InstalledVersions()
	if err != nil {
		t.Fatalf("InstalledVersions() error = %v", err)
	}
	want := []string{"v3.4.17", "v4.1.9", "v4.3.5", "v4.5.0-beta.1"}
	if !reflect.DeepEqual(versions, want) {
		t.Errorf("InstalledVersions() = %v; want %v", versions, want)
	}

	latest, err := LatestInstalledVersion()
	if err != nil {
		t.Fatalf("LatestInstalledVersion() error = %v", err)
	}
	if latest != "v4.5.0-beta.1" {
		t.Errorf("LatestInstalledVersion() = %s; want v4.5.0-beta.1", latest)
	}
}

func TestResolveVersion(t *testing.T) {
	t.Run("explicit version", func(t *testing.T) {
		useTempInstallDir(t)
		calls := stubLatestVersion(t, "v9.9.9", nil)

		got, err := ResolveVersion("4.3.5")
		if err != nil || got != "v4.3.5" {
			t.Errorf("ResolveVersion(\"4.3.5\") = %q, %v; want v4.3.5", got, err)
		}
		if *calls != 0 {
			t.Error("ResolveVersion with an explicit version should not look up the latest version")
		}
	})

	t.Run("invalid version", func(t *testing.T) {
		useTempInstallDir(t)
		if _, err := ResolveVersion("nope"); err == nil {
			t.Error("ResolveVersion(\"nope\") expected an error")
		}
	})

	t.Run("latest ignores installed versions", func(t *testing.T) {
		useTempInstallDir(t)
		calls := stubLatestVersion(t, "v4.3.3", nil)
		fakeInstall(t, "v4.3.5")

		got, err := ResolveVersion("latest")
		if err != nil || got != "v4.3.3" {
			t.Errorf("ResolveVersion(\"latest\") = %q, %v; want v4.3.3", got, err)
		}
		if *calls != 1 {
			t.Errorf("latest version looked up %d times; want 1", *calls)
		}
	})

	t.Run("latest lookup fails", func(t *testing.T) {
		useTempInstallDir(t)
		stubLatestVersion(t, "", errors.New("offline"))
		fakeInstall(t, "v4.3.5")

		if _, err := ResolveVersion("latest"); err == nil {
			t.Error("ResolveVersion(\"latest\") expected an error when the lookup fails")
		}
	})

	t.Run("newest installed version", func(t *testing.T) {
		useTempInstallDir(t)
		calls := stubLatestVersion(t, "v9.9.9", nil)
		fakeInstall(t, "v4.1.9")
		fakeInstall(t, "v4.3.5")

		got, err := ResolveVersion("")
		if err != nil || got != "v4.3.5" {
			t.Errorf("ResolveVersion(\"\") = %q, %v; want v4.3.5", got, err)
		}
		if *calls != 0 {
			t.Error("ResolveVersion should not look up the latest version when one is installed")
		}
	})

	t.Run("nothing installed uses latest online", func(t *testing.T) {
		useTempInstallDir(t)
		calls := stubLatestVersion(t, "v4.3.3", nil)

		got, err := ResolveVersion("")
		if err != nil || got != "v4.3.3" {
			t.Errorf("ResolveVersion(\"\") = %q, %v; want v4.3.3", got, err)
		}
		if *calls != 1 {
			t.Errorf("latest version looked up %d times; want 1", *calls)
		}
	})

	t.Run("latest lookup fails", func(t *testing.T) {
		useTempInstallDir(t)
		stubLatestVersion(t, "", errors.New("offline"))

		if _, err := ResolveVersion(""); err == nil {
			t.Error("ResolveVersion(\"\") expected an error when the lookup fails")
		}
	})
}

func TestExecutableUsesInstalledVersion(t *testing.T) {
	useTempInstallDir(t)
	stubLatestVersion(t, "", errors.New("should not be called"))
	want := fakeInstall(t, testVersion)

	got, err := Executable("")
	if err != nil {
		t.Fatalf("Executable(\"\") error = %v", err)
	}
	if got != want {
		t.Errorf("Executable(\"\") = %s; want %s", got, want)
	}
}

// TestExecutableLatestAlreadyInstalled checks that "latest" reuses the installed
// binary when the latest online version is already installed (no download)
func TestExecutableLatestAlreadyInstalled(t *testing.T) {
	useTempInstallDir(t)
	stubLatestVersion(t, testVersion, nil)
	fakeInstall(t, "v4.1.9")
	want := fakeInstall(t, testVersion)

	got, err := Executable(LatestVersion)
	if err != nil {
		t.Fatalf("Executable(\"latest\") error = %v", err)
	}
	if got != want {
		t.Errorf("Executable(\"latest\") = %s; want %s", got, want)
	}
}

// TestExecutableLatestNewerOnline checks that "latest" installs the latest online
// version when it is newer than the installed ones
func TestExecutableLatestNewerOnline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping network test in short mode")
	}

	installDir := useTempInstallDir(t)
	stubLatestVersion(t, testVersion, nil) // pretend v4.3.5 is the latest release
	fakeInstall(t, "v4.1.9")

	got, err := Executable(LatestVersion)
	if err != nil {
		t.Fatalf("Executable(\"latest\") error = %v", err)
	}
	if filepath.Dir(got) != filepath.Join(installDir, testVersion) {
		t.Errorf("Executable(\"latest\") = %s; want a binary in %s", got, filepath.Join(installDir, testVersion))
	}

	versions, err := InstalledVersions()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(versions, []string{"v4.1.9", testVersion}) {
		t.Errorf("InstalledVersions() = %v; want [v4.1.9 %s]", versions, testVersion)
	}
}

func TestLatestVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping network test in short mode")
	}

	v, err := latestVersion()
	if err != nil {
		t.Fatalf("latestVersion() error = %v", err)
	}
	if _, err := NormalizeVersion(v); err != nil {
		t.Errorf("latestVersion() returned %q, which is not a valid version: %v", v, err)
	}
}

// TestInstallUnknownVersion checks that installing a version that doesn't exist fails
func TestInstallUnknownVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping network test in short mode")
	}

	useTempInstallDir(t)
	err := Install("0.0.1")
	if err == nil {
		t.Fatal("Install(\"0.0.1\") expected an error")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("Install(\"0.0.1\") error = %v; want a 'does not exist' error", err)
	}
}

// TestInstall is an integration test that actually downloads and installs Tailwind CSS
// It's skipped in short mode to avoid unnecessary downloads during testing
func TestInstall(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	installDir := useTempInstallDir(t)

	// First check should show not installed
	installed, err := IsInstalled(testVersion)
	if err != nil {
		t.Fatalf("IsInstalled() error = %v", err)
	}

	if installed {
		t.Error("IsInstalled() = true before installation; want false")
	}

	// Install, passing the version without the "v" prefix
	err = Install("4.3.5")
	if err != nil {
		t.Fatalf("Install() error = %v", err)
	}

	// Second check should show installed
	installed, err = IsInstalled(testVersion)
	if err != nil {
		t.Fatalf("IsInstalled() after install error = %v", err)
	}

	if !installed {
		t.Error("IsInstalled() = false after installation; want true")
	}

	// Check that the file is in the version folder and is executable
	execPath, err := GetExecutablePath(testVersion)
	if err != nil {
		t.Fatalf("GetExecutablePath() error = %v", err)
	}
	if filepath.Dir(execPath) != filepath.Join(installDir, testVersion) {
		t.Errorf("binary installed in %s; want %s", filepath.Dir(execPath), filepath.Join(installDir, testVersion))
	}

	info, err := os.Stat(execPath)
	if err != nil {
		t.Fatalf("os.Stat(%s) error = %v", execPath, err)
	}

	// Check file permissions (should be executable)
	if info.Mode().Perm()&0o111 == 0 {
		t.Errorf("Installed binary is not executable: %v", info.Mode().Perm())
	}
}
