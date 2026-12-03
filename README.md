# tailwindcss-go

A Go package that automatically downloads and installs the [Tailwind CSS standalone CLI](https://tailwindcss.com/blog/standalone-cli) for your platform.

This is a port of [tailwindcss-rails](https://github.com/rails/tailwindcss-rails) to Go, providing similar functionality for Go applications.

## Features

- 🚀 Automatic platform detection (macOS, Linux, Windows)
- 📦 Downloads the correct Tailwind CSS binary for your architecture
- 🔧 Installs on first use - no manual setup required
- 🏷️ Choose the Tailwind CSS version with `-v`, or use the newest one you have installed
- 🎯 Supports all platforms that Tailwind CSS supports:
  - macOS (arm64, x64)
  - Linux (x64, arm64, armv7)
  - Windows (x64)

## Installation

```bash
go get github.com/kikihakiem/tailwindcss-go
```

## Usage

### As a Library

Use the package in your Go code to get the path to the Tailwind CSS executable:

```go
package main

import (
    "fmt"
    "os/exec"

    "github.com/kikihakiem/tailwindcss-go"
)

func main() {
    // Get the executable path (will download and install if needed).
    // Pass a version such as "4.3.5" or "v4.3.5", or "" to use the newest
    // installed version (or the latest release if none is installed).
    execPath, err := tailwindcss.Executable("")
    if err != nil {
        panic(err)
    }

    // Run Tailwind CSS
    cmd := exec.Command(execPath, "--help")
    output, err := cmd.Output()
    if err != nil {
        panic(err)
    }

    fmt.Println(string(output))
}
```

### As a Command-Line Tool

Install the CLI wrapper:

```bash
go install github.com/kikihakiem/tailwindcss-go/cmd/tailwindcss@latest
```

Then use it like the regular Tailwind CSS CLI:

```bash
# First run will download and install Tailwind CSS
tailwindcss --help

# Build your CSS
tailwindcss -i input.css -o output.css

# Watch for changes
tailwindcss -i input.css -o output.css --watch

# Minify for production
tailwindcss -i input.css -o output.css --minify
```

#### Choosing the Tailwind CSS version

Use `-v` to pick the version of the Tailwind CSS CLI to run. The version can be written with or without the `v` prefix:

```bash
tailwindcss -v 4.3.5 -i input.css -o output.css
tailwindcss -v v4.3.5 -i input.css -o output.css
tailwindcss -v=4.3.5 -i input.css -o output.css
tailwindcss --version 4.3.5 -i input.css -o output.css

# Use the latest Tailwind CSS release
tailwindcss -v latest -i input.css -o output.css

# Omit the version to use the latest installed one
tailwindcss -i input.css -o output.css
```

- If the version is not installed yet, it is downloaded. If that version doesn't exist, the command fails with an error.
- `-v latest` checks GitHub for the latest release. If it is already installed, it is used; otherwise it is downloaded.
- Without `-v`, the newest installed version is used. If no version is installed, the latest Tailwind CSS release is downloaded.
- Every other flag and argument is passed directly to the Tailwind CSS CLI.

#### Listing installed versions

```bash
tailwindcss -l        # or: tailwindcss --list
  v4.1.17
* v4.3.5
```

Versions are listed oldest first. The one marked with `*` is used when you don't pass `-v`.

## Configuration

### Custom Install Directory

By default, Tailwind CSS binaries are installed to `~/.tailwindcss-go/bin/`, with each version in its own folder named after the version:

```
~/.tailwindcss-go/bin/
├── v4.1.17/tailwindcss-macos-arm64
└── v4.3.5/tailwindcss-macos-arm64
```

You can customize the base directory by setting the `TAILWIND_INSTALL_DIR` environment variable:

```bash
export TAILWIND_INSTALL_DIR=/usr/local/bin
```

## How It Works

When you first use the package or CLI:

1. It decides which version to use: the one passed with `-v` (`latest` means the latest release on GitHub), otherwise the newest installed version, otherwise the latest release on GitHub
2. It detects your operating system and CPU architecture using Go's `runtime` package
3. Maps your platform to the corresponding Tailwind CSS binary name
4. Downloads the binary from the official [Tailwind CSS GitHub releases](https://github.com/tailwindlabs/tailwindcss/releases)
5. Installs it to `~/.tailwindcss-go/bin/<version>/` (or your custom directory)
6. Makes the binary executable

On subsequent uses, it checks if that version is already installed and skips the download.

## Supported Platforms

| Platform | Architecture | Tailwind Binary |
|----------|-------------|-----------------|
| macOS | arm64 | tailwindcss-macos-arm64 |
| macOS | x64 | tailwindcss-macos-x64 |
| Linux | x64 | tailwindcss-linux-x64 |
| Linux | arm64 | tailwindcss-linux-arm64 |
| Linux | armv7 | tailwindcss-linux-armv7 |
| Windows | x64 | tailwindcss-windows-x64.exe |

## API Reference

### Functions

Every `version` argument accepts versions with or without the `v` prefix (`"4.3.5"` or `"v4.3.5"`). `Executable`, `Install` and `ResolveVersion` also accept `"latest"` (the `LatestVersion` constant) for the latest published release.

#### `Executable(version string) (string, error)`
Returns the path to the Tailwind CSS executable of the given version, installing it if necessary. An empty version uses the newest installed version, or the latest release if none is installed.

#### `Install(version string) error`
Downloads and installs the given Tailwind CSS version if not already installed. Returns an error if the version doesn't exist. An empty version is resolved like in `Executable`.

#### `ResolveVersion(version string) (string, error)`
Returns the version that would be used, normalized with a `v` prefix.

#### `IsInstalled(version string) (bool, error)`
Checks if the given Tailwind CSS version is already installed.

#### `InstalledVersions() ([]string, error)`
Returns the installed versions, oldest first.

#### `LatestInstalledVersion() (string, error)`
Returns the newest installed version, or `""` if none is installed.

#### `NormalizeVersion(version string) (string, error)`
Validates a version and returns it with the `v` prefix.

#### `GetExecutablePath(version string) (string, error)`
Returns the full path where the executable of the given version should be installed.

#### `GetPlatformKey() string`
Returns the platform key for the current system (e.g., "darwin/arm64").

#### `GetBinaryFilename() (string, error)`
Returns the Tailwind CSS binary filename for the current platform.

## License

MIT License - see LICENSE file for details.

## Credits

Inspired by:
- [tailwindcss-rails](https://github.com/rails/tailwindcss-rails) by Rails team
- [tailwindcss-ruby](https://github.com/flavorjones/tailwindcss-ruby) by Mike Dalessio

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
