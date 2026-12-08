package main

import (
	"fmt"
	"io"
	"runtime"
	"runtime/debug"
)

// writeVersion prints what the Go toolchain recorded in the binary: the
// module version, the VCS revision and whether the work tree had changes,
// and the Go version and platform. Nothing has been released (ADR 0019,
// a proposal), so a build from a checkout prints a pseudo-version or
// (devel); go run and builds outside a repository record no revision.
func writeVersion(w io.Writer) {
	bi, ok := debug.ReadBuildInfo()
	fmt.Fprint(w, versionText(bi, ok, runtime.GOOS, runtime.GOARCH))
}

// versionText formats bi; ok false means the binary carries no build
// information.
func versionText(bi *debug.BuildInfo, ok bool, goos, goarch string) string {
	version, revision, modified, goVersion := "(devel)", "unknown", "", runtime.Version()
	if ok && bi != nil {
		if bi.Main.Version != "" {
			version = bi.Main.Version
		}
		if bi.GoVersion != "" {
			goVersion = bi.GoVersion
		}
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				if s.Value != "" {
					revision = s.Value
				}
			case "vcs.modified":
				if s.Value == "true" {
					modified = " (modified)"
				}
			}
		}
	}
	return fmt.Sprintf("rista %s\nrevision: %s%s\ngo: %s %s/%s\n", version, revision, modified, goVersion, goos, goarch)
}
