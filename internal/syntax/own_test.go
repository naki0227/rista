package syntax

import (
	"reflect"
	"testing"
	"unsafe"
)

// TestTreeOwnsItsText checks that no string in the syntax tree points into
// the source it was read from (own in lexer.go). The tree is alive while
// the program runs, and every such string would be one more reference into
// the source for the garbage collector (docs/adr/0013-string-values.md).
func TestTreeOwnsItsText(t *testing.T) {
	src := "FUNC double(n Int) Int { RETURN n + n }᛬\n" +
		"total := 12᛬ rate := 2.5e3᛬ s := ᚛text᚜᛬ VAR a []Int᛬ a = [1᛫ 2]᛬\n" +
		"FOR total < 100 { IF rate > 1.0 { total = total + double(a[0]) } ELSE { BREAK } }᛬\n" +
		"print(total)᛬ print(s)"
	prog, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	begin := uintptr(unsafe.Pointer(unsafe.StringData(src)))
	found := 0
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer, reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				walk(v.Field(i))
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		case reflect.String:
			s := v.String()
			if s == "" {
				return
			}
			found++
			if p := uintptr(unsafe.Pointer(unsafe.StringData(s))); p >= begin && p < begin+uintptr(len(src)) {
				t.Errorf("%q in the tree points into the source", s)
			}
		}
	}
	walk(reflect.ValueOf(prog))
	if found < 25 {
		t.Fatalf("found %d strings in the tree, want the names and numbers of the program", found)
	}
}
