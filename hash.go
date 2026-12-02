package spatial

import (
	"fmt"
	"iter"
	"math"
	"slices"

	geom "github.com/gravitton/geometry"
)

// Hash is a uniform spatial hash: keys stored with their boxes in square cells of one size over an
// unbounded plane.
//
// The zero value is not usable; NewHash builds one.
type Hash[K comparable, T geom.Number] struct {
	cellSize T
	slots    []slot[K, T]
	keys     map[K]int
	cells    map[cell]int
	buckets  []bucket
	large    slotList
	occupied cellBox
}

// NewHash returns an empty hash with square cells of the given size. It panics for a cell size
// that is not positive and finite.
func NewHash[K comparable, T geom.Number](cellSize T) *Hash[K, T] {
	if !(cellSize > 0) || !geom.IsFinite(cellSize) {
		panic(fmt.Errorf("%w %v: must be positive and finite", ErrInvalidCellSize, cellSize))
	}

	return &Hash[K, T]{
		cellSize: cellSize,
		keys:     map[K]int{},
		cells:    map[cell]int{},
		occupied: noCells,
	}
}

// CellSize returns the side of a cell.
func (h *Hash[K, T]) CellSize() T {
	return h.cellSize
}

// Set stores the key with the box, its corners put in order, replacing the box it had.
func (h *Hash[K, T]) Set(key K, box geom.Box[T]) {
	box = box.Canonical()

	i, ok := h.keys[key]
	if ok && h.slots[i].box == box {
		return
	}

	cells, large := h.cellsFor(box)
	if !ok {
		h.keys[key] = len(h.slots)
		h.slots = append(h.slots, slot[K, T]{key: key})
		h.place(len(h.slots)-1, box, cells, large)

		return
	}

	s := &h.slots[i]
	if large == s.large && (large || cells == s.cells) {
		s.box = box

		return
	}

	h.unplace(i)
	h.place(i, box, cells, large)
}

// Delete removes the key; a key not stored is ignored.
func (h *Hash[K, T]) Delete(key K) {
	i, ok := h.keys[key]
	if !ok {
		return
	}

	h.unplace(i)

	last := len(h.slots) - 1
	if i != last {
		h.slots[i] = h.slots[last]
		h.keys[h.slots[i].key] = i
		h.renumber(last, i)
	}

	h.slots[last] = slot[K, T]{}
	h.slots = h.slots[:last]
	delete(h.keys, key)
}

// Clear removes every key.
func (h *Hash[K, T]) Clear() {
	clear(h.slots)
	h.slots = h.slots[:0]
	clear(h.keys)
	clear(h.cells)
	h.buckets = h.buckets[:0]
	h.large = h.large[:0]
	h.occupied = noCells
}

// place stores the slot's key with the box over its cells, or with the large keys, as cellsFor
// gives them.
func (h *Hash[K, T]) place(i int, box geom.Box[T], cells cellBox, large bool) {
	s := &h.slots[i]
	s.box, s.cells, s.large = box, cells, large

	if large {
		h.large = append(h.large, i)

		return
	}

	h.occupied = h.occupied.union(cells)
	for y := cells.min.Y; y <= cells.max.Y; y++ {
		for x := cells.min.X; x <= cells.max.X; x++ {
			b := h.bucketFor(geom.Pt(x, y))
			b.slots = append(b.slots, i)
		}
	}
}

// bucketFor returns the bucket of the cell, taking the next one for a cell that held no key, with
// the list of a bucket emptied before where one is kept past the end.
func (h *Hash[K, T]) bucketFor(at cell) *bucket {
	if n, ok := h.cells[at]; ok {
		return &h.buckets[n]
	}

	n := len(h.buckets)
	h.cells[at] = n
	h.buckets = slices.Grow(h.buckets, 1)[:n+1]

	b := &h.buckets[n]
	b.cell, b.slots = at, b.slots[:0]

	return b
}

// unplace removes the slot's key from the cells it is over.
func (h *Hash[K, T]) unplace(i int) {
	s := &h.slots[i]
	if s.large {
		h.large = h.large.without(i)

		return
	}

	for y := s.cells.min.Y; y <= s.cells.max.Y; y++ {
		for x := s.cells.min.X; x <= s.cells.max.X; x++ {
			n := h.cells[geom.Pt(x, y)]
			b := &h.buckets[n]
			b.slots = b.slots.without(i)
			if len(b.slots) == 0 {
				h.drop(n)
			}
		}
	}
}

// drop removes the emptied n-th bucket and its cell, the last bucket moved into its place. The
// emptied one is kept past the end, so the next cell to fill takes its list and a key moving across
// a border allocates nothing.
func (h *Hash[K, T]) drop(n int) {
	delete(h.cells, h.buckets[n].cell)

	last := len(h.buckets) - 1
	if n != last {
		h.buckets[n], h.buckets[last] = h.buckets[last], h.buckets[n]
		h.cells[h.buckets[n].cell] = n
	}

	h.buckets = h.buckets[:last]
}

// renumber points the lists the slot's key is in from one slot to another.
func (h *Hash[K, T]) renumber(from, to int) {
	s := &h.slots[to]
	if s.large {
		h.large.replace(from, to)

		return
	}

	for y := s.cells.min.Y; y <= s.cells.max.Y; y++ {
		for x := s.cells.min.X; x <= s.cells.max.X; x++ {
			h.buckets[h.cells[geom.Pt(x, y)]].slots.replace(from, to)
		}
	}
}

// cellsFor returns the cells a key with the box is spread over, and whether it is large instead:
// too many cells, or a coordinate that is NaN, infinite or beyond the cells.
func (h *Hash[K, T]) cellsFor(box geom.Box[T]) (cellBox, bool) {
	if !isFinite(box) {
		return noCells, true
	}

	cells := h.cellsAround(box)
	if cells.isLarge() {
		return noCells, true
	}

	return cells, false
}

// cellsAround returns the cells within the tolerance of a finite box.
func (h *Hash[K, T]) cellsAround(box geom.Box[T]) cellBox {
	box = box.Canonical()

	if geom.IsInteger[T]() {
		return cellBox{
			geom.Pt(axisIndex(box.Min.X, h.cellSize), axisIndex(box.Min.Y, h.cellSize)),
			geom.Pt(axisIndex(box.Max.X, h.cellSize), axisIndex(box.Max.Y, h.cellSize)),
		}
	}

	a, b, size := box.Min.Float(), box.Max.Float(), float64(h.cellSize)
	margin := tolerance[T](magnitudeOf(a, b))

	return cellBox{
		geom.Pt(axisIndex(a.X-margin, size), axisIndex(a.Y-margin, size)),
		geom.Pt(axisIndex(b.X+margin, size), axisIndex(b.Y+margin, size)),
	}
}

// Get returns the box stored with the key, and false where the key is not stored.
func (h *Hash[K, T]) Get(key K) (geom.Box[T], bool) {
	i, ok := h.keys[key]
	if !ok {
		return geom.Box[T]{}, false
	}

	return h.slots[i].box, true
}

// Len returns the number of keys stored.
func (h *Hash[K, T]) Len() int {
	return len(h.slots)
}

// All returns every key with its box, in no particular order. The hash must not change while it
// is ranged.
func (h *Hash[K, T]) All() iter.Seq2[K, geom.Box[T]] {
	return func(yield func(K, geom.Box[T]) bool) {
		for _, s := range h.slots {
			if !yield(s.key, s.box) {
				return
			}
		}
	}
}

// QueryBox returns the keys whose box touches the given one, in no particular order.
func (h *Hash[K, T]) QueryBox(box geom.Box[T]) []K {
	return h.AppendQueryBox(nil, box)
}

// AppendQueryBox appends the keys of QueryBox to dst and returns the extended slice.
func (h *Hash[K, T]) AppendQueryBox(dst []K, box geom.Box[T]) []K {
	h.eachTouching(box, func(i int) {
		dst = append(dst, h.slots[i].key)
	})

	return dst
}

// QueryPoint returns the keys whose box contains the point, in no particular order.
func (h *Hash[K, T]) QueryPoint(point geom.Point[T]) []K {
	return h.AppendQueryPoint(nil, point)
}

// AppendQueryPoint appends the keys of QueryPoint to dst and returns the extended slice.
func (h *Hash[K, T]) AppendQueryPoint(dst []K, point geom.Point[T]) []K {
	return h.AppendQueryBox(dst, geom.Box[T]{Min: point, Max: point})
}

// QuerySegment returns the keys whose box the segment meets, in no particular order. The hash must
// not change while it is ranged.
func (h *Hash[K, T]) QuerySegment(segment geom.Segment[T]) iter.Seq[K] {
	return func(yield func(K) bool) {
		start, end := segment.Start.Float(), segment.End.Float()
		h.walk(geom.Ry(start, end.Subtract(start)), 1, magnitudeOf(start, end), segment.IntersectsBox, yield)
	}
}

// AppendQuerySegment appends the keys of QuerySegment to dst and returns the extended slice.
func (h *Hash[K, T]) AppendQuerySegment(dst []K, segment geom.Segment[T]) []K {
	for key := range h.QuerySegment(segment) {
		dst = append(dst, key)
	}

	return dst
}

// QueryRay returns the keys whose box the ray meets, in no particular order. The hash must not
// change while it is ranged.
func (h *Hash[K, T]) QueryRay(ray geom.Ray[T]) iter.Seq[K] {
	return func(yield func(K) bool) {
		h.walk(ray.Float(), math.Inf(1), magnitudeOf(ray.Origin.Float()), ray.IntersectsBox, yield)
	}
}

// AppendQueryRay appends the keys of QueryRay to dst and returns the extended slice.
func (h *Hash[K, T]) AppendQueryRay(dst []K, ray geom.Ray[T]) []K {
	for key := range h.QueryRay(ray) {
		dst = append(dst, key)
	}

	return dst
}

// Pairs returns every pair of keys whose boxes touch, each pair once in no particular order.
func (h *Hash[K, T]) Pairs() []Pair[K] {
	return h.AppendPairs(nil)
}

// AppendPairs appends the pairs of Pairs to dst and returns the extended slice.
func (h *Hash[K, T]) AppendPairs(dst []Pair[K]) []Pair[K] {
	h.eachPair(func(a, b *slot[K, T]) {
		dst = append(dst, Pair[K]{a.key, b.key})
	})

	return dst
}

// eachTouching calls visit with every key whose box touches the given one, once: by a scan for a
// box with a NaN or infinite coordinate, else the large keys and then those in the cells it
// touches.
func (h *Hash[K, T]) eachTouching(box geom.Box[T], visit func(i int)) {
	if !isFinite(box) {
		for i := range h.slots {
			if h.slots[i].box.IntersectsBox(box) {
				visit(i)
			}
		}

		return
	}

	for _, i := range h.large {
		if h.slots[i].box.IntersectsBox(box) {
			visit(i)
		}
	}

	h.eachInCells(box, visit)
}

// eachInCells calls visit with every key kept in the cells the finite box touches whose box
// touches it, once: in the first cell its own cells and the given box's share.
func (h *Hash[K, T]) eachInCells(box geom.Box[T], visit func(i int)) {
	cells, ok := h.cellsAround(box).clip(h.occupied)
	if !ok {
		return
	}

	if cells.area() <= int64(len(h.buckets)) {
		for y := cells.min.Y; y <= cells.max.Y; y++ {
			for x := cells.min.X; x <= cells.max.X; x++ {
				at := geom.Pt(x, y)
				h.eachInCell(at, h.slotsIn(at), cells, box, visit)
			}
		}

		return
	}

	for _, b := range h.buckets {
		if cells.contains(b.cell) {
			h.eachInCell(b.cell, b.slots, cells, box, visit)
		}
	}
}

// eachInCell calls visit with the keys of the cell's list that eachInCells reports there.
func (h *Hash[K, T]) eachInCell(at cell, list slotList, cells cellBox, box geom.Box[T], visit func(i int)) {
	for _, i := range list {
		if s := &h.slots[i]; s.firstIn(cells) == at && s.box.IntersectsBox(box) {
			visit(i)
		}
	}
}

// eachPair calls visit with the slots of every pair of keys whose boxes touch, each pair once.
func (h *Hash[K, T]) eachPair(visit func(a, b *slot[K, T])) {
	for _, filled := range h.buckets {
		for n, i := range filled.slots {
			a := &h.slots[i]
			for _, j := range filled.slots[n+1:] {
				b := &h.slots[j]
				if a.firstIn(b.cells) == filled.cell && a.box.IntersectsBox(b.box) {
					visit(a, b)
				}
			}
		}
	}

	for n, i := range h.large {
		a := &h.slots[i]
		for _, j := range h.large[n+1:] {
			if b := &h.slots[j]; a.box.IntersectsBox(b.box) {
				visit(a, b)
			}
		}

		if !isFinite(a.box) {
			for j := range h.slots {
				if b := &h.slots[j]; !b.large && a.box.IntersectsBox(b.box) {
					visit(a, b)
				}
			}
			continue
		}

		h.eachInCells(a.box, func(j int) {
			visit(a, &h.slots[j])
		})
	}
}

// walk yields the keys whose box the cast meets, the large ones first and then the others at the
// first cell of theirs the cast passes, until yield returns false. A cast with a coordinate that is
// NaN or infinite has no cells to walk, and geom has it meet no box.
func (h *Hash[K, T]) walk(ray geom.Ray[float64], reach, magnitude float64, meets func(geom.Box[T]) bool, yield func(K) bool) {
	for _, i := range h.large {
		if s := &h.slots[i]; meets(s.box) && !yield(s.key) {
			return
		}
	}

	if !geom.IsFinite(magnitude) || !ray.Vector.IsFinite() {
		return
	}

	c, ok := newCast[T](ray, reach, magnitude, float64(h.cellSize), h.occupied)
	if !ok {
		return
	}

	previous := noSpan
	for y := c.first; ; y += c.step {
		columns := c.row(y)

		more := c.cells(y, columns, func(at cell) bool {
			for _, i := range h.slotsIn(at) {
				s := &h.slots[i]
				if c.enters(s.cells, at, columns, previous) && meets(s.box) && !yield(s.key) {
					return false
				}
			}

			return true
		})
		if !more || y == c.last {
			return
		}

		previous = columns
	}
}

// slotsIn returns the slots of the keys in the cell, none for a cell that holds no key.
func (h *Hash[K, T]) slotsIn(c cell) slotList {
	if n, ok := h.cells[c]; ok {
		return h.buckets[n].slots
	}

	return nil
}

// bucket is the slots of the keys in one cell, kept in a slice so that walking every cell follows
// the changes made to the hash rather than the order of a map.
type bucket struct {
	cell  cell
	slots slotList
}
