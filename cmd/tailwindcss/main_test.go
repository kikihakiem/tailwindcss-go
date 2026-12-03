package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/aitorcas23/tailwindcss-go"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantVersion string
		wantList    bool
		wantRest    []string
		wantErr     bool
	}{
		{"no args", nil, "", false, []string{}, false},
		{"only passthrough", []string{"-i", "in.css", "-o", "out.css"}, "", false, []string{"-i", "in.css", "-o", "out.css"}, false},
		{"version", []string{"-v", "4.3.5"}, "4.3.5", false, []string{}, false},
		{"long version", []string{"--version", "4.3.5"}, "4.3.5", false, []string{}, false},
		{"version first", []string{"-v", "4.3.5", "-i", "in.css"}, "4.3.5", false, []string{"-i", "in.css"}, false},
		{"version with prefix", []string{"-v", "v4.3.5"}, "v4.3.5", false, []string{}, false},
		{"latest", []string{"-v", "latest", "--watch"}, "latest", false, []string{"--watch"}, false},
		{"version in the middle", []string{"-i", "in.css", "-v", "4.3.5", "--minify"}, "4.3.5", false, []string{"-i", "in.css", "--minify"}, false},
		{"equals form", []string{"-v=4.3.5", "--watch"}, "4.3.5", false, []string{"--watch"}, false},
		{"short list", []string{"-l"}, "", true, []string{}, false},
		{"long list", []string{"--list"}, "", true, []string{}, false},
		{"missing value", []string{"-i", "in.css", "-v"}, "", false, nil, true},
		{"empty equals value", []string{"-v="}, "", false, nil, true},
		{"given twice", []string{"-v", "4.3.5", "-v", "4.1.17"}, "", false, nil, true},
		{"long and short version", []string{"-v", "4.3.5", "--version", "4.1.17"}, "", false, nil, true},
		{"list with version", []string{"-l", "-v", "4.3.5"}, "", false, nil, true},
		{"list with passthrough", []string{"--list", "-i", "in.css"}, "", false, nil, true},
		{"other flags untouched", []string{"-vv", "-m", "-ll"}, "", false, []string{"-vv", "-m", "-ll"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := parseArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseArgs(%v) error = %v; wantErr %v", tt.args, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if opts.version != tt.wantVersion {
				t.Errorf("parseArgs(%v) version = %q; want %q", tt.args, opts.version, tt.wantVersion)
			}
			if opts.list != tt.wantList {
				t.Errorf("parseArgs(%v) list = %v; want %v", tt.args, opts.list, tt.wantList)
			}
			if !reflect.DeepEqual(opts.rest, tt.wantRest) {
				t.Errorf("parseArgs(%v) rest = %v; want %v", tt.args, opts.rest, tt.wantRest)
			}
		})
	}
}

func TestListVersions(t *testing.T) {
	installDir := t.TempDir()
	t.Setenv("TAILWIND_INSTALL_DIR", installDir)

	var out bytes.Buffer
	if err := listVersions(&out); err != nil {
		t.Fatalf("listVersions() error = %v", err)
	}
	if !strings.HasPrefix(out.String(), "No Tailwind CSS versions installed") {
		t.Errorf("listVersions() with nothing installed = %q", out.String())
	}

	for _, v := range []string{"v4.3.5", "v4.1.9", "v3.4.17"} {
		execPath, err := tailwindcss.GetExecutablePath(v)
		if err != nil {
			t.Skipf("unsupported platform: %v", err)
		}
		if err := os.MkdirAll(filepath.Dir(execPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(execPath, []byte("fake"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	out.Reset()
	if err := listVersions(&out); err != nil {
		t.Fatalf("listVersions() error = %v", err)
	}
	want := "  v3.4.17\n  v4.1.9\n* v4.3.5\n"
	if out.String() != want {
		t.Errorf("listVersions() = %q; want %q", out.String(), want)
	}
}
