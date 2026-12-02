package spatial

import (
	geom "github.com/gravitton/geometry"
)

// region is what a query of a wrapped hash looks for, moved back into the world from each copy of
// the world it reaches: a box, or the segment of a cast where isCast.
type region[T geom.Number] struct {
	box     geom.Box[T]
	segment geom.Segment[T]
	isCast  bool
}

// boxRegion returns the region of a box query.
func boxRegion[T geom.Number](box geom.Box[T]) region[T] {
	return region[T]{box: box}
}

// castRegion returns the region of a cast along the segment.
func castRegion[T geom.Number](segment geom.Segment[T]) region[T] {
	return region[T]{segment: segment, isCast: true}
}

// bounds returns the box the region spans, its corners in order.
func (r region[T]) bounds() geom.Box[T] {
	if r.isCast {
		return r.segment.Bounds()
	}

	return r.box.Canonical()
}

// moved returns the region moved by the offset.
func (r region[T]) moved(offset geom.Vector[T]) region[T] {
	if r.isCast {
		return castRegion(r.segment.Translate(offset))
	}

	return boxRegion(r.box.Translate(offset))
}

// meets reports whether the region meets the box, as the inner hash decides it.
func (r region[T]) meets(box geom.Box[T]) bool {
	if r.isCast {
		return r.segment.IntersectsBox(box)
	}

	return box.IntersectsBox(r.box)
}
