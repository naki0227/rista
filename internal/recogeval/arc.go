package recogeval

import (
	"math"
	"strings"
)

// The part of web/arc.mjs that web/layout.mjs places the statements with: how
// much of a ring a text needs. It is a copy and may drift; layout-golden.json
// pins both, as it does layout.go.
const (
	textMax   = 0.1  // the largest letter, of the radius of the ring
	arcBefore = 0.4  // between an anchor and its text, in letters
	arcAfter  = 0.7  // between a text and what comes next, in letters
	markerDeg = 10.0 // kept free before the start marker
	frontDeg  = 40.0
	apart     = 12.0 // letters, more than its need, for every text
	floorDeg  = 5.0
)

// textItem is one item of a ring: a text, or a circle or rectangle.
type textItem struct {
	text string
	kid  bool
}

var arcMarks = [][2]rune{{0x300, 0x36f}, {0x1ab0, 0x1aff}, {0x1dc0, 0x1dff}, {0x200b, 0x200d}, {0x20d0, 0x20ff}, {0x3099, 0x309a}, {0xfe00, 0xfe0f}, {0xfe20, 0xfe2f}}

// letterWidth is the room of one character, in letters.
func letterWidth(c rune) float64 {
	for _, m := range arcMarks {
		if c >= m[0] && c <= m[1] {
			return 0
		}
	}
	switch {
	case strings.ContainsRune(" .,:;'`|!ijlI()[]{}᛫᛬ᛁ‘’‚‹›", c):
		return 0.42
	case strings.ContainsRune("mwMW@%ᛗᛞᛥ᛭ЖМФШЩЫЮжмфшщыюÆŒæœ©®", c):
		return 0.95
	case c >= 0x1100 && (c < 0x1680 || c >= 0x2010):
		return 1.1
	case c >= 'A' && c <= 'Z':
		return 0.74
	}
	return 0.66
}

func textNeed(text string) float64 {
	sum := 0.0
	for _, c := range text {
		sum += letterWidth(c)
	}
	return arcBefore + sum + arcAfter
}

// share returns the angles of the items of a ring: by need, a child counting
// as child letters, and at least floorDeg each.
func share(items []textItem, child float64) []float64 {
	n := float64(len(items))
	front := math.Min(frontDeg, 360/(n+1))
	floor := math.Min(floorDeg, front)
	back := math.Min(markerDeg, math.Max(0, 360-front-floor*n))
	weights := make([]float64, len(items))
	for i, it := range items {
		if weights[i] = child; !it.kid {
			weights[i] = textNeed(it.text) + apart
		}
	}
	low := make([]bool, len(items))
	each := 0.0
	for more := true; more; {
		more = false
		left, total := 360-front-back, 0.0
		for i, w := range weights {
			if low[i] {
				left -= floor
			} else {
				total += w
			}
		}
		if each = 0; total > 0 {
			each = left / total
		}
		for i, w := range weights {
			if !low[i] && w*each < floor {
				low[i], more = true, true
			}
		}
	}
	at := make([]float64, len(items))
	from := front
	for i, w := range weights {
		slot := floor
		if !low[i] {
			slot = w * each
		}
		if at[i] = from; items[i].kid {
			at[i] = from + (slot-floor)/2
		}
		from += slot
	}
	return at
}

// letterFits is the size at which every text fits, up to textMax.
func letterFits(items []textItem, at []float64) float64 {
	size := textMax
	for i, it := range items {
		if it.kid {
			continue
		}
		var gap float64
		if i < len(items)-1 {
			gap = at[i+1] - at[i]
		} else {
			gap = 360 - at[i]
			gap -= math.Min(markerDeg, gap*0.3)
		}
		size = math.Min(size, gap*math.Pi/180/textNeed(it.text))
	}
	return size
}
