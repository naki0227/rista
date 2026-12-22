package recoggate

// pageWork limits what one Check may try (試案). The gate lowers the whole
// reading once for each move and each alternative, in the thread of the page:
// without a limit, a reading within the limits of input.go held it for more
// than nine minutes. In the TinyGo build a million of work took about half a
// second to two seconds.
const pageWork = 6_000_000

// work estimates the time of the perturbations and the alternatives: how
// often the reading is lowered, times what one lowering has to read. It
// depends only on the reading, so that every build gives the same verdict.
func (g *gate) work() int64 {
	d := g.r.Diagram
	lowered := int64(1)
	for _, alts := range g.r.Alternatives {
		lowered += int64(len(alts))
	}
	size, points := 0, 0
	for _, c := range d.Circles {
		size += len(c.Label)
		for _, s := range c.Segments {
			size += len(s.Text)
		}
		points += len(c.Segments)
	}
	for _, r := range d.Rects {
		size += len(r.Label)
		for _, f := range r.Fields {
			size += len(f.Text)
		}
		points += len(r.Fields)
	}
	if g.r.Sigma > 0 {
		// The moves of single: eight directions and four more for what lies
		// on a circle or in a rectangle, and two radii.
		lowered += jointTries + int64(len(d.Circles))*(8+12+2) + int64(len(d.Rects))*4*8 + int64(points)*12
	}
	// Reading the nesting compares every two shapes.
	shapes := int64(len(d.Circles) + len(d.Rects))
	return lowered * (int64(size) + 8*int64(points) + shapes*shapes/32)
}
