package arrays

import (
	"strconv"
	"testing"
)

// TestDefaultElementsText: the budget in the helpers of the generated C++
// is the interpreter's.
func TestDefaultElementsText(t *testing.T) {
	if got := strconv.Itoa(DefaultElements); got != DefaultElementsText {
		t.Errorf("DefaultElementsText = %s, want %s", DefaultElementsText, got)
	}
}
