package recogeval

import "sort"

// doubter raises the doubts of the simulated recognizer. It draws from its
// own random numbers, one per boundary whatever the rates are: the reading
// without its doubts does not depend on the rates, and a higher rate raises
// every doubt of a lower one and more.
type doubter struct {
	missed, spurious float64
	draw             func() float64
	out              []Doubt
}

func newDoubter(n Noise) *doubter {
	return &doubter{missed: n.DoubtRate, spurious: n.FalseDoubtRate, draw: newRand(n.Seed ^ doubtSeed).Float64}
}

// doubtSeed separates the random numbers of the doubts from the others.
const doubtSeed = 0x646f756274

func (d *doubter) dropped(id string, at float64) {
	if d.draw() < d.missed {
		d.out = append(d.out, Doubt{Kind: Missing, ID: id, At: at})
	}
}

func (d *doubter) kept(id string) {
	if d.draw() < d.spurious {
		d.out = append(d.out, Doubt{Kind: Extra, ID: id})
	}
}

// doubts returns the doubts without repeats: two boundaries missed at one
// place are one doubt.
func (d *doubter) doubts() []Doubt {
	sort.Slice(d.out, func(i, j int) bool {
		a, b := d.out[i], d.out[j]
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.At < b.At
	})
	var out []Doubt
	for i, x := range d.out {
		if i == 0 || x != d.out[i-1] {
			out = append(out, x)
		}
	}
	return out
}
