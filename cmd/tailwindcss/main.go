package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/aitorcas23/tailwindcss-go"
)

// options holds the flags handled by this wrapper. Everything else is passed
// through to the Tailwind CSS CLI.
type options struct {
	version string   // -v / --version: version to use ("" means newest installed)
	list    bool     // -l / --list: list the installed versions
	rest    []string // arguments for the Tailwind CSS CLI
}

// parseArgs pulls the wrapper's own flags out of args and returns the remaining
// arguments untouched so they can be passed to the Tailwind CSS CLI.
// The version can be given as "-v 4.3.5" or "-v=4.3.5".
func parseArgs(args []string) (options, error) {
	opts := options{rest: make([]string, 0, len(args))}
	versionSet := false

	for i := 0; i < len(args); i++ {
		arg := args[i]

		var value string
		switch {
		case arg == "-l" || arg == "--list":
			opts.list = true
			continue
		case arg == "-v" || arg == "--version":
			if i+1 >= len(args) {
				return options{}, errors.New("flag -v needs a version, e.g. -v 4.3.5 or -v latest")
			}
			i++
			value = args[i]
		case strings.HasPrefix(arg, "-v="):
			value = strings.TrimPrefix(arg, "-v=")
		default:
			opts.rest = append(opts.rest, arg)
			continue
		}

		if versionSet {
			return options{}, errors.New("flag -v given more than once")
		}
		if value == "" {
			return options{}, errors.New("flag -v needs a version, e.g. -v 4.3.5 or -v latest")
		}
		opts.version = value
		versionSet = true
	}

	if opts.list && (versionSet || len(opts.rest) > 0) {
		return options{}, errors.New("flag -l/--list can't be combined with other arguments")
	}

	return opts, nil
}

// listVersions prints the installed versions, oldest first. The version used
// when no -v flag is given (the newest one) is marked with "*".
func listVersions(w io.Writer) error {
	versions, err := tailwindcss.InstalledVersions()
	if err != nil {
		return err
	}

	if len(versions) == 0 {
		installDir, err := tailwindcss.GetInstallDir()
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "No Tailwind CSS versions installed in %s\n", installDir)
		return nil
	}

	for i, v := range versions {
		marker := " "
		if i == len(versions)-1 {
			marker = "*"
		}
		fmt.Fprintf(w, "%s %s\n", marker, v)
	}
	return nil
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	if opts.list {
		if err := listVersions(os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	version, args := opts.version, opts.rest

	// Get the path to the Tailwind CSS executable (will install if needed)
	execPath, err := tailwindcss.Executable(version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// If no arguments are left for Tailwind CSS, just show which executable is used
	if len(args) == 0 {
		fmt.Printf("Tailwind CSS executable: %s\n", execPath)
		fmt.Println("Run with --help to see available options")
		return
	}

	// Execute the Tailwind CSS binary with the remaining arguments passed through
	// Use syscall.Exec to replace the current process (like exec in shell)
	argv := append([]string{execPath}, args...)

	// Try to exec directly (Unix-like systems)
	if err := syscall.Exec(execPath, argv, os.Environ()); err != nil {
		// If exec fails (e.g., on Windows), fall back to running as subprocess
		cmd := exec.Command(execPath, args...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			fmt.Fprintf(os.Stderr, "Error running Tailwind CSS: %v\n", err)
			os.Exit(1)
		}
	}
}
