package interp_test

import (
	"testing"

	"github.com/naki0227/rista/internal/compiler"
)

func bench(b *testing.B, src string) {
	c, err := compiler.Compile(src)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := c.Run(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLoop(b *testing.B) {
	bench(b, "VAR i Int᛬ VAR s Int᛬ FOR i < 10000 { i = i + 1᛬ s = s + i % 7 }᛬ print(s)")
}

func BenchmarkCalls(b *testing.B) {
	bench(b, "FUNC f(n Int) Int { RETURN n % 7 }᛬ VAR i Int᛬ VAR s Int᛬ FOR i < 10000 { i = i + 1᛬ s = s + f(i) }᛬ print(s)")
}

func BenchmarkFib(b *testing.B) {
	bench(b, "FUNC fib(n Int) Int { IF n < 2 { RETURN n } RETURN fib(n - 1) + fib(n - 2) }᛬ print(fib(18))")
}

// The String benchmarks (ADR 0022): appending one character at a time, a
// + whose result is not kept, and sorting Strings. Appending 5,000
// characters fits the string limit with or without the in-place append.
func BenchmarkAppend5k(b *testing.B) {
	bench(b, "VAR i Int᛬ VAR s String᛬ FOR i < 5000 { s = s + ᚛x᚜᛬ i = i + 1 }᛬ print(len(s))")
}

func BenchmarkConcat(b *testing.B) {
	bench(b, "VAR i Int᛬ VAR n Int᛬ s := ᚛ab᚜᛬ FOR i < 10000 { t := s + toString(i % 10)᛬ n = n + len(t)᛬ i = i + 1 }᛬ print(n)")
}

func BenchmarkStringSort(b *testing.B) {
	bench(b, "VAR a []String᛬ VAR i Int᛬ FOR i < 5000 { push(a᛫ toString((i * 7919) % 10007))᛬ i = i + 1 }᛬ sort(a)᛬ print(a[0])")
}
