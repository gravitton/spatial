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
	if cellSize <= 0 || !geom.IsFinite(cellSize) {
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
	for at := range cells.all() {
		b := h.bucketFor(at)
		b.slots = append(b.slots, i)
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

	for at := range s.cells.all() {
		n := h.cells[at]
		b := &h.buckets[n]
		b.slots = b.slots.without(i)
		if len(b.slots) == 0 {
			h.drop(n)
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

	for at := range s.cells.all() {
		h.buckets[h.cells[at]].slots.replace(from, to)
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
		size := geom.SzU(h.cellSize)

		return cellBox{cellAt(box.Min, size), cellAt(box.Max, size)}
	}

	a, b, size := box.Min.Float(), box.Max.Float(), geom.SzU(float64(h.cellSize))
	margin := tolerance[T](magnitudeOf(a, b))

	return cellBox{cellAt(a.AddXY(-margin, -margin), size), cellAt(b.AddXY(margin, margin), size)}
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
		for at := range cells.all() {

			h.eachInCell(at, h.slotsIn(at), cells, box, visit)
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

// slot is one stored key: its box, the cells it is spread over, and whether it is large instead,
// kept in the one list every query scans.
type slot[K comparable, T geom.Number] struct {
	key   K
	box   geom.Box[T]
	cells cellBox
	large bool
}

// firstIn returns the first cell of the box the slot's cells and the given ones share, the one
// cell a key spread over several is reported in.
func (s *slot[K, T]) firstIn(cells cellBox) cell {
	return cell{max(s.cells.min.column, cells.min.column), max(s.cells.min.row, cells.min.row)}
}

// slotList is the slots of the keys in one cell, or of the large keys, in no order.
type slotList []int

// without returns the list with the slot removed, the last one moved into its place.
func (l slotList) without(i int) slotList {
	last := len(l) - 1
	l[slices.Index(l, i)] = l[last]

	return l[:last]
}

// replace points the list from one slot to another.
func (l slotList) replace(from, to int) {
	l[slices.Index(l, from)] = to
}

// cell is a cell by its column and row.
type cell struct {
	column, row int
}

// cellBox is the cells from min to max inclusive; one with min past max on an axis is empty.
type cellBox struct {
	min, max cell
}

const (
	// maxCell is the largest index of a cell on either axis. A coordinate beyond the cells it
	// reaches is clamped into the outermost one, so an index never overflows.
	maxCell = 1 << 30
	// largeCells is the most cells a key is spread over; a key over more is kept in one list every
	// query scans.
	largeCells = 256
)

// noCells is the empty box of cells, the identity of union.
var noCells = cellBox{cell{1, 1}, cell{0, 0}}

// isEmpty reports whether the box holds no cell.
func (r cellBox) isEmpty() bool {
	return r.min.column > r.max.column || r.min.row > r.max.row
}

// contains reports whether the cell is in the box.
func (r cellBox) contains(c cell) bool {
	return r.min.column <= c.column && c.column <= r.max.column && r.min.row <= c.row && c.row <= r.max.row
}

// area returns the number of cells in a box that is not empty.
func (r cellBox) area() int64 {
	return (int64(r.max.column) - int64(r.min.column) + 1) * (int64(r.max.row) - int64(r.min.row) + 1)
}

// at returns the n-th cell of the box, row by row from its min.
func (r cellBox) at(n int64) cell {
	width := int64(r.max.column - r.min.column + 1)

	return cell{r.min.column + int(n%width), r.min.row + int(n/width)}
}

// all returns an iterator over the cells of the box, row by row from its min. It ignores what
// yield returns, since no caller stops early and a stop would be a branch no test reaches; a loop
// that breaks makes the runtime panic, and must restore the check.
func (r cellBox) all() iter.Seq[cell] {
	return func(yield func(cell) bool) {
		for row := r.min.row; row <= r.max.row; row++ {
			for column := r.min.column; column <= r.max.column; column++ {
				yield(cell{column, row})
			}
		}
	}
}

// bounds returns the region the cells cover, for cells of the size.
func (r cellBox) bounds(size float64) geom.Box[float64] {
	return geom.Box[float64]{
		Min: geom.Pt(float64(float64(r.min.column)*size), float64(float64(r.min.row)*size)),
		Max: geom.Pt(float64(float64(r.max.column+1)*size), float64(float64(r.max.row+1)*size)),
	}
}

// isLarge reports whether a key over the box is kept out of the cells: it is spread over more
// than largeCells, or reaches a clamped outermost cell, where its true extent is unknown.
func (r cellBox) isLarge() bool {
	return r.area() > largeCells || r.min.column == -maxCell || r.min.row == -maxCell || r.max.column == maxCell || r.max.row == maxCell
}

// outset returns the cells with n more on each side.
func (r cellBox) outset(n int) cellBox {
	return cellBox{cell{r.min.column - n, r.min.row - n}, cell{r.max.column + n, r.max.row + n}}
}

// clip returns the cells in both boxes, and false where there are none.
func (r cellBox) clip(other cellBox) (cellBox, bool) {
	common := cellBox{
		cell{max(r.min.column, other.min.column), max(r.min.row, other.min.row)},
		cell{min(r.max.column, other.max.column), min(r.max.row, other.max.row)},
	}

	return common, !common.isEmpty()
}

// union returns the smallest box holding both.
func (r cellBox) union(other cellBox) cellBox {
	if r.isEmpty() {
		return other
	}

	return cellBox{
		cell{min(r.min.column, other.min.column), min(r.min.row, other.min.row)},
		cell{max(r.max.column, other.max.column), max(r.max.row, other.max.row)},
	}
}

// cellAt returns the cell the point is in, on a lattice of cells of the size from the origin,
// clamped to the cells there are.
func cellAt[N geom.Number](point geom.Point[N], size geom.Size[N]) cell {
	return cell{axisIndex(point.X, size.Width), axisIndex(point.Y, size.Height)}
}

// axisIndex returns the index on one axis, column or row, of the cell a coordinate is in, clamped
// to the cells there are. An integer coordinate is divided exactly, where a float64 division could
// round one on a border into the cell beside it.
func axisIndex[N geom.Number](v, size N) int {
	return int(max(-maxCell, min(maxCell, float64(geom.FloorDiv(v, size)))))
}

// tolerance returns the margin a box is grown by before its cells are taken: four times the
// boundary tolerance geom compares at the magnitude, so a touch geom admits across a cell border
// is never lost to rounding. It is zero for an integer T, which geom compares exactly.
func tolerance[T geom.Number](magnitude float64) float64 {
	return float64(4 * geom.EpsilonAt[T](magnitude))
}

// isFinite reports whether no coordinate of the box is NaN or infinite.
func isFinite[T geom.Number](box geom.Box[T]) bool {
	return box.Min.IsFinite() && box.Max.IsFinite()
}

// magnitudeOf returns the largest absolute coordinate of the points, the magnitude geom takes its
// tolerance from.
func magnitudeOf(points ...geom.Point[float64]) float64 {
	magnitude := 0.0
	for _, point := range points {
		magnitude = max(magnitude, math.Abs(point.X), math.Abs(point.Y))
	}

	return magnitude
}
