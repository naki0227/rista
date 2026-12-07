package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestCPPDifferential generates random well-typed programs and checks that
// the compiled C++ and the interpreter agree on stdout, stderr and exit
// status. It needs a C++ compiler and is skipped unless RISTA_CPP_DIFF is set
// to the number of programs (CI runs it in the cpp job).
func TestCPPDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	cxx := os.Getenv("CXX")
	if cxx == "" {
		cxx = "c++"
	}
	seed := int64(1)
	if s, err := strconv.ParseInt(os.Getenv("RISTA_CPP_DIFF_SEED"), 10, 64); err == nil {
		seed = s
	}
	dir := t.TempDir()
	skipped := 0
	defer func() {
		t.Logf("%d programs, %d rejected at compile time (constant overflow or division by zero)", n, skipped)
	}()
	for i := 0; i < n; i++ {
		g := &progGen{rng: rand.New(rand.NewSource(seed + int64(i)))}
		src := g.program()
		c, err := Compile(src)
		if err != nil && (strings.Contains(err.Error(), "constant integer overflow") || strings.Contains(err.Error(), "division by zero")) {
			skipped++
			continue
		}
		if err != nil {
			t.Fatalf("generated program does not compile: %v\n%s", err, src)
		}
		wantOut, runErr := c.Run()
		wantErr, wantStatus := "", 0
		if runErr != nil {
			wantErr, wantStatus = runErr.Error()+"\n", 1
		}

		cppPath := filepath.Join(dir, fmt.Sprintf("p%d.cpp", i))
		binPath := filepath.Join(dir, fmt.Sprintf("p%d", i))
		if err := os.WriteFile(cppPath, []byte(c.CPP()), 0o644); err != nil {
			t.Fatal(err)
		}
		build := exec.Command(cxx, "-std=c++20", "-Wall", "-Wextra", "-Wpedantic", "-Werror",
			"-fsanitize=undefined", "-fno-sanitize-recover=all", cppPath, "-o", binPath)
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("C++ build failed: %v\n%s\n%s", err, out, src)
		}
		var stdout, stderr bytes.Buffer
		run := exec.Command(binPath)
		run.Stdout, run.Stderr = &stdout, &stderr
		status := 0
		if err := run.Run(); err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatal(err)
			}
			status = exit.ExitCode()
		}
		if stdout.String() != wantOut || stderr.String() != wantErr || status != wantStatus {
			t.Fatalf("program %d (seed %d) differs\nsource:\n%s\nC++: exit %d stdout %q stderr %q\ninterp: exit %d stdout %q stderr %q",
				i, seed+int64(i), src, status, stdout.String(), stderr.String(), wantStatus, wantOut, wantErr)
		}
	}
}

// progGen builds random well-typed linear programs. Literals cluster near
// the Int limits so that overflow paths are exercised.
type progGen struct {
	rng   *rand.Rand
	ints  []string
	bools []string
	names int // counter for unique variable names (shadowing is an error)
	loops int // enclosing FOR loops
}

var edgeInts = []string{"0", "1", "2", "3", "9223372036854775807", "9223372036854775806", "4611686018427387904", "3037000500"}

func (g *progGen) program() string {
	var b strings.Builder
	g.list(&b, 0, 2+g.rng.Intn(8))
	return b.String()
}

// list writes n statements at the given block depth.
func (g *progGen) list(b *strings.Builder, depth, n int) {
	for i := 0; i < n; i++ {
		b.WriteString(strings.Repeat("    ", depth))
		b.WriteString(g.stmt(depth))
		b.WriteString("᛬\n")
	}
}

// block writes { ... } with its own scope: names declared inside are
// forgotten afterwards.
func (g *progGen) block(depth int, prefix string) string {
	ints, bools := len(g.ints), len(g.bools)
	defer func() { g.ints, g.bools = g.ints[:ints], g.bools[:bools] }()
	var b strings.Builder
	b.WriteString("{\n")
	if prefix != "" {
		b.WriteString(strings.Repeat("    ", depth+1) + prefix + "᛬\n")
	}
	g.list(&b, depth+1, g.rng.Intn(4))
	b.WriteString(strings.Repeat("    ", depth) + "}")
	return b.String()
}

func (g *progGen) name(prefix string) string {
	g.names++
	return fmt.Sprintf("%s%d", prefix, g.names)
}

func (g *progGen) stmt(depth int) string {
	if depth < 2 {
		switch g.rng.Intn(8) {
		case 0:
			s := "IF " + g.boolExpr(2) + " " + g.block(depth, "")
			if g.rng.Intn(2) == 0 {
				s += " ELSE " + g.block(depth, "")
			}
			return s
		case 1:
			// Every loop counts with a variable that the random statements
			// never assign, and counts first, so CONTINUE cannot loop forever.
			k := g.name("k")
			pad := strings.Repeat("    ", depth)
			bound := g.rng.Intn(5)
			g.loops++
			defer func() { g.loops-- }()
			if g.rng.Intn(2) == 0 {
				return fmt.Sprintf("%s := 0᛬\n%sFOR %s < %d %s", k, pad, k, bound, g.block(depth, k+" = "+k+" + 1"))
			}
			return fmt.Sprintf("%s := 0᛬\n%sFOR %s", k, pad, g.block(depth, fmt.Sprintf("%s = %s + 1᛬ IF %s > %d { BREAK }", k, k, k, bound)))
		case 2:
			if g.loops > 0 {
				return "IF " + g.boolExpr(2) + " { " + []string{"BREAK", "CONTINUE"}[g.rng.Intn(2)] + " }"
			}
		}
	}
	switch k := g.rng.Intn(5); {
	case k == 0 || len(g.ints)+len(g.bools) == 0:
		name := g.name("v")
		if g.rng.Intn(2) == 0 {
			defer func() { g.ints = append(g.ints, name) }()
			if g.rng.Intn(3) == 0 {
				return "VAR " + name + " Int"
			}
			return name + " := " + g.intExpr(3)
		}
		defer func() { g.bools = append(g.bools, name) }()
		return "VAR " + name + " Bool = " + g.boolExpr(3)
	case k == 1 && len(g.ints) > 0:
		return g.ints[g.rng.Intn(len(g.ints))] + " = " + g.intExpr(3)
	case k == 2 && len(g.bools) > 0:
		return g.bools[g.rng.Intn(len(g.bools))] + " = " + g.boolExpr(3)
	case k == 3:
		return "print(" + g.boolExpr(3) + ")"
	default:
		return "print(" + g.intExpr(3) + ")"
	}
}

func (g *progGen) intExpr(depth int) string {
	if depth == 0 || g.rng.Intn(3) == 0 {
		if len(g.ints) > 0 && g.rng.Intn(2) == 0 {
			return g.ints[g.rng.Intn(len(g.ints))]
		}
		return edgeInts[g.rng.Intn(len(edgeInts))]
	}
	switch g.rng.Intn(7) {
	case 0:
		return "-" + "(" + g.intExpr(depth-1) + ")"
	case 1:
		return "(" + g.intExpr(depth-1) + " - " + g.intExpr(depth-1) + ")"
	case 2:
		return "(" + g.intExpr(depth-1) + " * " + g.intExpr(depth-1) + ")"
	case 3:
		// A divisor that is often 0, -1 or 1 at run time.
		divisor := g.intExpr(depth - 1)
		if g.rng.Intn(2) == 0 {
			divisor = "(" + divisor + " - " + divisor + " - " + []string{"0", "1"}[g.rng.Intn(2)] + ")"
		}
		return "(" + g.intExpr(depth-1) + " " + []string{"/", "%"}[g.rng.Intn(2)] + " " + divisor + ")"
	default:
		return "(" + g.intExpr(depth-1) + " + " + g.intExpr(depth-1) + ")"
	}
}

func (g *progGen) boolExpr(depth int) string {
	if depth == 0 || g.rng.Intn(4) == 0 {
		if len(g.bools) > 0 && g.rng.Intn(2) == 0 {
			return g.bools[g.rng.Intn(len(g.bools))]
		}
		return []string{"TRUE", "FALSE"}[g.rng.Intn(2)]
	}
	switch g.rng.Intn(5) {
	case 0:
		return "!(" + g.boolExpr(depth-1) + ")"
	case 1:
		ops := []string{"<", ">", "<=", ">=", "==", "!="}
		return "(" + g.intExpr(depth-1) + " " + ops[g.rng.Intn(len(ops))] + " " + g.intExpr(depth-1) + ")"
	case 2:
		return "(" + g.boolExpr(depth-1) + " == " + g.boolExpr(depth-1) + ")"
	case 3:
		return "(" + g.boolExpr(depth-1) + " && " + g.boolExpr(depth-1) + ")"
	default:
		return "(" + g.boolExpr(depth-1) + " || " + g.boolExpr(depth-1) + ")"
	}
}
