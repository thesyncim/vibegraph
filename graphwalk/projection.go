package graphwalk

// Projection selects edge fields and an optional filter predicate for packed
// adjacency page encoding.
type Projection struct {
	Blocks               bool // groups of up to eight weights followed by IDs
	Weight, Filter, Edge uint16
	Predicate            []byte
	Value                []byte
}

// Width returns the encoded byte width of one edge entry in this projection.
func (p Projection) Width() int {
	n := 4
	if p.Weight != 0 {
		n += 8
	}
	if p.Edge != 0 {
		n += 8
	}
	return n
}
