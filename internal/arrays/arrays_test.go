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

// TestCostTexts: the costs in the helpers of the generated C++ are the
// interpreter's.
func TestCostTexts(t *testing.T) {
	for _, c := range []struct {
		n    int
		text string
	}{{ArrayCost, ArrayCostText}, {SetKeyCost, SetKeyCostText}, {MapKeyCost, MapKeyCostText}} {
		if got := strconv.Itoa(c.n); got != c.text {
			t.Errorf("cost text %s, want %s", c.text, got)
		}
	}
}
