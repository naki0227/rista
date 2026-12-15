package compiler

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// layoutSource is a program with a STRUCT inside a CLASS, array fields of
// Int, of a STRUCT and of objects, an INTERFACE field and a class behind
// that interface (which gets a base in C++). The first three %s are the
// array fields of the one Box it makes and the fourth is an Int argument of
// op; layoutVariants changes only those.
const layoutSource = `STRUCT P {
    x Int᛬
    name String᛬
}
INTERFACE Op {
    FUNC op(a Int᛫ b Int) Int᛬
}
CLASS MinOp {
    FUNC op(a Int᛫ b Int) Int {
        RETURN min(a᛫ b)᛬
    }
}
CLASS Box {
    p P᛬
    name String᛬
    items []Int᛬
    ps []P᛬
    kids []Box᛬
    m Op᛬
    next Box᛬
    FUNC total() Int {
        RETURN len(SELF.items) + len(SELF.ps) + len(SELF.kids)᛬
    }
}
VAR none Box᛬
b := Box(P(1᛫ ᚛a᚜)᛫ ᚛n᚜᛫ %s᛫ %s᛫ %s᛫ MinOp()᛫ NIL)᛬
print(b.total())᛬
print(b.m.op(%s᛫ 2))᛬
`

// layoutVariants fill the placeholders of layoutSource: empty, short and
// long arrays with different contents, and an Int argument of op.
var layoutVariants = [][4]string{
	{"fill(0᛫ 0)", "fill(0᛫ P(0᛫ ᚛᚜))", "fill(0᛫ none)", "1"},
	{"[1᛫ 2᛫ 3]", "[P(2᛫ ᚛b᚜)]", "[Box(P(3᛫ ᚛c᚜)᛫ ᚛d᚜᛫ [4]᛫ [P(5᛫ ᚛e᚜)]᛫ fill(0᛫ none)᛫ MinOp()᛫ NIL)]", "-7"},
	{"fill(100000᛫ 9)", "fill(1000᛫ P(6᛫ ᚛long name᚜))", "fill(500᛫ none)", "3"},
}

// layoutTypes are the C++ types whose size TestCPPDifferentialLayout
// compares (cppgen: r_ for a STRUCT, c_ for a CLASS, i_ for an INTERFACE).
var layoutTypes = []string{"r_P", "c_MinOp", "c_Box", "i_Op"}

// layoutStructs returns the C++ definitions of the records, interfaces and
// classes of a generated program: everything from the first forward
// declaration of a class to the first out-of-class member function.
func layoutStructs(t *testing.T, cpp string) string {
	t.Helper()
	start := strings.Index(cpp, "struct c_")
	end := strings.Index(cpp, "c_MinOp::f_op(")
	if start < 0 || end < start {
		t.Fatalf("cannot find the class definitions in the generated C++:\n%s", cpp)
	}
	return cpp[start:end]
}

// TestLayoutDoesNotDependOnArrays checks the fixed layout of ADR 0024 7.7
// (D0024-15 (a)) on the generated text: programs that differ only in the
// lengths and contents of the arrays they put in an object give the same
// C++ definitions of the records, interfaces and classes. It needs no C++
// compiler; TestCPPDifferentialLayout compiles them.
func TestLayoutDoesNotDependOnArrays(t *testing.T) {
	var first string
	for i, v := range layoutVariants {
		src := fmt.Sprintf(layoutSource, v[0], v[1], v[2], v[3])
		c, err := Compile(src)
		if err != nil {
			t.Fatalf("variant %d does not compile: %v\n%s", i, err, src)
		}
		defs := layoutStructs(t, c.CPP())
		for _, want := range []string{"rista_array<std::int64_t> m_items;", "rista_array<r_P> m_ps;", "rista_array<o_Box> m_kids;", "r_P m_p;"} {
			if !strings.Contains(defs, want) {
				t.Fatalf("variant %d: the class definitions lack %q:\n%s", i, want, defs)
			}
		}
		if i == 0 {
			first = defs
		} else if defs != first {
			t.Fatalf("variant %d changes the class definitions:\n%s\nvariant 0:\n%s", i, defs, first)
		}
	}
}

// layoutProbe is appended to a generated translation unit. Its
// static_asserts hold on every conforming compiler: an array field is one
// reference (a shared_ptr to a vector), whatever the array holds, a STRUCT
// field is the record itself, embedded by value, and an object field is a
// pointer. Its initializer, which runs before main, prints the sizes of
// layoutTypes and ends the process, so the program itself does not run.
func layoutProbe() string {
	var b strings.Builder
	b.WriteString(`
#include <cstdio>
static_assert(std::is_same_v<decltype(c_Box::m_items), rista_array<std::int64_t>>);
static_assert(std::is_same_v<decltype(c_Box::m_ps), rista_array<r_P>>);
static_assert(std::is_same_v<decltype(c_Box::m_kids), rista_array<o_Box>>);
static_assert(std::is_same_v<rista_array<std::int64_t>, std::shared_ptr<std::vector<std::int64_t>>>);
static_assert(std::is_same_v<decltype(c_Box::m_p), r_P>);
static_assert(std::is_same_v<decltype(c_Box::m_next), c_Box*>);
static_assert(sizeof(rista_array<std::int64_t>) == sizeof(rista_array<r_P>));
[[maybe_unused]] static const int rista_layout_probe = [] {
    std::printf("`)
	for i, ty := range layoutTypes {
		if i > 0 {
			b.WriteString(" ")
		}
		b.WriteString(ty + "=%zu")
	}
	b.WriteString(`\n"`)
	for _, ty := range layoutTypes {
		b.WriteString(", sizeof(" + ty + ")")
	}
	b.WriteString(`);
    std::fflush(stdout);
    std::_Exit(0);
    return 0;
}();
`)
	return b.String()
}

// TestCPPDifferentialLayout compiles the programs of
// TestLayoutDoesNotDependOnArrays with layoutProbe appended and checks
// that sizeof of every record, interface and class is the same in all of
// them (ADR 0024 7.7, D0024-15 (a): the layout does not depend on the
// lengths of arrays). It adds nothing to the generated code. Like the
// other tests that run the C++ compiler, it runs only when RISTA_CPP_DIFF
// is a positive number (its name matches the -run pattern of the CI job
// cpp), and it fails rather than skips when the compiler ($CXX, else c++)
// cannot be run, so a missing compiler in CI does not pass silently.
func TestCPPDifferentialLayout(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	cxx := os.Getenv("CXX")
	if cxx == "" {
		cxx = "c++"
	}
	dir := t.TempDir()
	var first string
	for i, v := range layoutVariants {
		src := fmt.Sprintf(layoutSource, v[0], v[1], v[2], v[3])
		c, err := Compile(src)
		if err != nil {
			t.Fatalf("variant %d does not compile: %v\n%s", i, err, src)
		}
		cppPath, binPath := filepath.Join(dir, fmt.Sprintf("v%d.cpp", i)), filepath.Join(dir, fmt.Sprintf("v%d", i))
		if err := os.WriteFile(cppPath, []byte(c.CPP()+layoutProbe()), 0o644); err != nil {
			t.Fatal(err)
		}
		build := exec.Command(cxx, "-std=c++20", "-Wall", "-Wextra", "-Wpedantic", "-Werror", cppPath, "-o", binPath)
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("variant %d: C++ build failed: %v\n%s", i, err, out)
		}
		out, err := exec.Command(binPath).Output()
		if err != nil {
			t.Fatalf("variant %d: the probe failed: %v (output %q)", i, err, out)
		}
		sizes := string(out)
		t.Logf("variant %d: %s", i, strings.TrimSpace(sizes))
		if !strings.HasPrefix(sizes, "r_P=") || !strings.HasSuffix(sizes, "\n") || strings.Count(sizes, "=") != len(layoutTypes) {
			t.Fatalf("variant %d: the probe printed %q, not the sizes", i, sizes)
		}
		if i == 0 {
			first = sizes
		} else if sizes != first {
			t.Fatalf("variant %d: sizes %q differ from variant 0 %q", i, sizes, first)
		}
	}
}
