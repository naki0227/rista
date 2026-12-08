package interp

import (
	"path/filepath"
	"strings"
	"testing"
)

// exampleDirs are the directories of example programs: the language
// examples and the AtCoder problems.
var exampleDirs = []string{"../../examples", "../../examples/atcoder"}

// debugExampleDirs are the directories that the step debugger tests run.
// They compare the frames at every step, so under the race detector the
// AtCoder problems would take about 100 s more (measured 16 s → 121 s
// on 4 cores); the plain build runs them all (about +14 s).
var debugExampleDirs = func() []string {
	if raceEnabled {
		return exampleDirs[:1]
	}
	return exampleDirs
}()

// examplePaths lists the .rist files of every directory in dirs. An
// empty directory fails, so that a moved directory is not skipped.
func examplePaths(t *testing.T, dirs []string) []string {
	t.Helper()
	var paths []string
	for _, dir := range dirs {
		files, err := filepath.Glob(filepath.Join(dir, "*.rist"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no examples in %s: %v", dir, err)
		}
		paths = append(paths, files...)
	}
	return paths
}

// exampleName is the path of an example below examples/, such as
// "fizzbuzz.rist" or "atcoder/lis.rist", so that names never clash.
func exampleName(path string) string {
	return strings.TrimPrefix(filepath.ToSlash(path), "../../examples/")
}
