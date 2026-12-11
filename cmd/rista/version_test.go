package main

import (
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	code, out, errOut := call(t, "", "version")
	lines := strings.Split(out, "\n")
	if code != 0 || errOut != "" || len(lines) != 4 || lines[3] != "" {
		t.Fatalf("got %d %q %q", code, out, errOut)
	}
	if !strings.HasPrefix(lines[0], "rista ") || !strings.HasPrefix(lines[1], "revision: ") {
		t.Errorf("got %q", out)
	}
	if want := "go: " + runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH; lines[2] != want {
		t.Errorf("got %q, want %q", lines[2], want)
	}
	if code, _, errOut := call(t, "", "version", "x"); code != 2 || !strings.HasPrefix(errOut, "rista: version takes no arguments\nusage:") {
		t.Errorf("version x: %d %q", code, errOut)
	}
	if code, _, errOut := call(t, "", "-version"); code != 2 || !strings.HasPrefix(errOut, "usage:") {
		t.Errorf("-version: %d %q", code, errOut)
	}
}

func TestVersionText(t *testing.T) {
	stamped := &debug.BuildInfo{
		GoVersion: "go1.27.4",
		Main:      debug.Module{Path: "github.com/naki0227/rista", Version: "v0.0.0-20261208134856-801bdab01234+dirty"},
		Settings: []debug.BuildSetting{
			{Key: "vcs", Value: "git"},
			{Key: "vcs.revision", Value: "801bdab0123456789"},
			{Key: "vcs.modified", Value: "true"},
		},
	}
	clean := &debug.BuildInfo{
		GoVersion: "go1.27.4",
		Main:      debug.Module{Version: "v0.1.0"},
		Settings:  []debug.BuildSetting{{Key: "vcs.revision", Value: "abc"}, {Key: "vcs.modified", Value: "false"}},
	}
	tests := []struct {
		name string
		bi   *debug.BuildInfo
		ok   bool
		want string
	}{
		{"stamped", stamped, true, "rista v0.0.0-20261208134856-801bdab01234+dirty\nrevision: 801bdab0123456789 (modified)\ngo: go1.27.4 linux/amd64\n"},
		{"clean", clean, true, "rista v0.1.0\nrevision: abc\ngo: go1.27.4 linux/amd64\n"},
		// go run, or a build outside a repository: no version, no revision.
		{"go run", &debug.BuildInfo{GoVersion: "go1.27.4", Main: debug.Module{Version: "(devel)"}}, true, "rista (devel)\nrevision: unknown\ngo: go1.27.4 linux/amd64\n"},
		{"empty", &debug.BuildInfo{}, true, "rista (devel)\nrevision: unknown\ngo: " + runtime.Version() + " linux/amd64\n"},
		{"no build info", nil, false, "rista (devel)\nrevision: unknown\ngo: " + runtime.Version() + " linux/amd64\n"},
	}
	for _, tt := range tests {
		if got := versionText(tt.bi, tt.ok, "linux", "amd64"); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}
