package spatial

import (
	"fmt"
	"iter"
	"math"

	geom "github.com/gravitton/geometry"
)

// WrappedHash is a uniform spatial hash over a world whose opposite edges meet: a box reaching past
// an edge goes on from the edge across from it, and two keys touch where any copy of one box by
// whole extents of the world touches the other. A ray, which across edges that meet would never
// end, is cast as far as one full wrap.
//
// The zero value is not usable; NewWrappedHash builds one.
type WrappedHash[K comparable, T geom.Number] struct {
	world  geom.Box[T]
	images *Hash[image[K], T]
	len    int
}

// NewWrappedHash returns an empty hash with square cells of the given size over the world. It
// panics for a cell size that is not positive and finite, and for a world without a positive and
// finite extent on each axis.
func NewWrappedHash[K comparable, T geom.Number](cellSize T, world geom.Box[T]) *WrappedHash[K, T] {
	world = world.Canonical()
	if !(world.Width() > 0) || !(world.Height() > 0) || !isFinite(world) {
		panic(fmt.Errorf("%w %v: must have a positive and finite extent on each axis", ErrInvalidWorld, world))
	}

	return &WrappedHash[K, T]{
		world:  world,
		images: NewHash[image[K]](cellSize),
	}
}

// CellSize returns the side of a cell.
func (h *WrappedHash[K, T]) CellSize() T {
	return h.images.CellSize()
}

// Set stores the key with the box, its corners put in order and moved by whole extents of the
// world so that its Min lies in it, replacing the box it had. A box with a NaN or infinite
// coordinate is not stored, and the key touches nothing until it is set again.
func (h *WrappedHash[K, T]) Set(key K, box geom.Box[T]) {
	if !isFinite(box) {
		h.Delete(key)

		return
	}

	if _, ok := h.Get(key); !ok {
		h.len++
	}

	box = box.Canonical()
	placed := h.world.WrapBox(box)

	for s := range shifts {
		if moved := placed.Translate(h.offset(s)); moved.IntersectsBox(h.world) {
			h.images.Set(image[K]{key, s}, moved)
		} else {
			h.images.Delete(image[K]{key, s})
		}
	}
}

// Delete removes the key; a key not stored is ignored.
func (h *WrappedHash[K, T]) Delete(key K) {
	if _, ok := h.Get(key); ok {
		h.len--
	}

	for s := range shifts {
		h.images.Delete(image[K]{key, s})
	}
}

// Clear removes every key.
func (h *WrappedHash[K, T]) Clear() {
	h.images.Clear()
	h.len = 0
}

// offset returns the vector that moves an image back across the edges of the shift.
func (h *WrappedHash[K, T]) offset(s shift) geom.Vector[T] {
	var offset geom.Vector[T]
	if s&shiftX != 0 {
		offset.X = -h.world.Width()
	}
	if s&shiftY != 0 {
		offset.Y = -h.world.Height()
	}

	return offset
}

// Get returns the box stored with the key, as Set placed it, and false where the key is not
// stored.
func (h *WrappedHash[K, T]) Get(key K) (geom.Box[T], bool) {
	return h.images.Get(image[K]{key, 0})
}

// Len returns the number of keys stored.
func (h *WrappedHash[K, T]) Len() int {
	return h.len
}

// All returns every key with its box as Set placed it, in no particular order. The hash must not
// change while it is ranged.
func (h *WrappedHash[K, T]) All() iter.Seq2[K, geom.Box[T]] {
	return func(yield func(K, geom.Box[T]) bool) {
		for stored, box := range h.images.All() {
			if stored.shift == 0 && !yield(stored.key, box) {
				return
			}
		}
	}
}

// QueryBox returns the keys whose box touches the given one, across the edges of the world too, in
// no particular order. A box with a NaN or infinite coordinate touches nothing.
func (h *WrappedHash[K, T]) QueryBox(box geom.Box[T]) []K {
	return h.AppendQueryBox(nil, box)
}

// AppendQueryBox appends the keys of QueryBox to dst and returns the extended slice.
func (h *WrappedHash[K, T]) AppendQueryBox(dst []K, box geom.Box[T]) []K {
	h.query(boxRegion(box), func(key K) bool {
		dst = append(dst, key)

		return true
	})

	return dst
}

// QueryPoint returns the keys whose box contains the point, across the edges of the world too, in
// no particular order. A point with a NaN or infinite coordinate is in no box.
func (h *WrappedHash[K, T]) QueryPoint(point geom.Point[T]) []K {
	return h.AppendQueryPoint(nil, point)
}

// AppendQueryPoint appends the keys of QueryPoint to dst and returns the extended slice.
func (h *WrappedHash[K, T]) AppendQueryPoint(dst []K, point geom.Point[T]) []K {
	return h.AppendQueryBox(dst, geom.Box[T]{Min: point, Max: point})
}

// QuerySegment returns the keys whose box the segment meets, across the edges of the world too, in
// no particular order. A segment with a NaN or infinite coordinate meets nothing. The hash must
// not change while it is ranged.
func (h *WrappedHash[K, T]) QuerySegment(segment geom.Segment[T]) iter.Seq[K] {
	return func(yield func(K) bool) {
		h.query(castRegion(segment), yield)
	}
}

// AppendQuerySegment appends the keys of QuerySegment to dst and returns the extended slice.
func (h *WrappedHash[K, T]) AppendQuerySegment(dst []K, segment geom.Segment[T]) []K {
	for key := range h.QuerySegment(segment) {
		dst = append(dst, key)
	}

	return dst
}

// QueryRay returns the keys whose box the ray meets within one full wrap, in no particular order:
// the ray is cut where it has crossed one whole extent of the world on the axis it moves fastest
// along, so one along an axis goes around once, back to its origin. A ray of no vector is its
// origin alone, and one with a NaN or infinite coordinate meets nothing. For an integer T the cut
// is rounded into T. The hash must not change while it is ranged.
func (h *WrappedHash[K, T]) QueryRay(ray geom.Ray[T]) iter.Seq[K] {
	return func(yield func(K) bool) {
		if !ray.Origin.IsFinite() || !ray.Vector.IsFinite() {
			return
		}

		h.query(castRegion(h.fullWrap(ray)), yield)
	}
}

// AppendQueryRay appends the keys of QueryRay to dst and returns the extended slice.
func (h *WrappedHash[K, T]) AppendQueryRay(dst []K, ray geom.Ray[T]) []K {
	for key := range h.QueryRay(ray) {
		dst = append(dst, key)
	}

	return dst
}

// Pairs returns every pair of keys whose boxes touch, across the edges of the world too, each pair
// once in no particular order.
func (h *WrappedHash[K, T]) Pairs() []Pair[K] {
	return h.AppendPairs(nil)
}

// AppendPairs appends the pairs of Pairs to dst and returns the extended slice.
func (h *WrappedHash[K, T]) AppendPairs(dst []Pair[K]) []Pair[K] {
	h.images.eachPair(func(a, b *slot[image[K], T]) {
		if h.reports(a.key, b.key) {
			dst = append(dst, Pair[K]{a.key.key, b.key.key})
		}
	})

	return dst
}

// query calls yield with every key whose box the region meets, until yield returns false. The
// region is moved back into the world from each copy of the world its bounds reach, and a key is
// reported at the first copy, and the first shift there, at which the region meets one of its
// images, so once without any state written.
func (h *WrappedHash[K, T]) query(r region[T], yield func(K) bool) {
	bounds := r.bounds()
	if !isFinite(bounds) {
		return
	}

	copies := h.copiesAround(bounds)
	for n := range copies.area() {
		moved := r.moved(h.offsetFrom(copies.at(n)))
		if !moved.meets(h.world) {
			continue
		}

		more := h.eachImage(moved, func(found image[K]) bool {
			return !h.meetsFirst(r, copies, n, found) || yield(found.key)
		})
		if !more {
			return
		}
	}
}

// eachImage calls visit with every image whose box the region meets, until visit returns false,
// and reports whether it went on to the end.
func (h *WrappedHash[K, T]) eachImage(r region[T], visit func(image[K]) bool) bool {
	if r.isCast {
		for found := range h.images.QuerySegment(r.segment) {
			if !visit(found) {
				return false
			}
		}

		return true
	}

	more := true
	h.images.eachTouching(r.box, func(i int) {
		more = more && visit(h.images.slots[i].key)
	})

	return more
}

// meetsFirst reports whether the image, met by the region moved back from the n-th copy, is the
// first image of its key the region meets: at no earlier copy, and at this one at no lower shift.
func (h *WrappedHash[K, T]) meetsFirst(r region[T], copies cellBox, n int64, met image[K]) bool {
	for m := range n + 1 {
		moved := r.moved(h.offsetFrom(copies.at(m)))
		if !moved.meets(h.world) {
			continue
		}

		last := shifts
		if m == n {
			last = met.shift
		}

		for s := range last {
			if box, ok := h.images.Get(image[K]{met.key, s}); ok && moved.meets(box) {
				return false
			}
		}
	}

	return true
}

// copiesAround returns the copies of the world, counted in whole extents from it, that the bounds
// reach, with one more on each side for the tolerance.
func (h *WrappedHash[K, T]) copiesAround(bounds geom.Box[T]) cellBox {
	size := h.world.Size().Float()
	from := bounds.Min.Float().Subtract(h.world.Min.Float())
	to := bounds.Max.Float().Subtract(h.world.Min.Float())

	return cellBox{
		geom.Pt(axisIndex(from.X, size.Width)-1, axisIndex(from.Y, size.Height)-1),
		geom.Pt(axisIndex(to.X, size.Width)+1, axisIndex(to.Y, size.Height)+1),
	}
}

// offsetFrom returns the vector that moves a region back into the world from the copy of it at the
// cell, counted in whole extents of the world.
func (h *WrappedHash[K, T]) offsetFrom(at cell) geom.Vector[T] {
	return geom.Vector[T]{X: -T(at.X) * h.world.Width(), Y: -T(at.Y) * h.world.Height()}
}

// fullWrap returns the finite ray cut where it has crossed one whole extent of the world on the
// axis it moves fastest along, its origin alone for a ray of no vector.
func (h *WrappedHash[K, T]) fullWrap(ray geom.Ray[T]) geom.Segment[T] {
	vector := ray.Vector.Float()

	reach := math.Inf(1)
	if vector.X != 0 {
		reach = min(reach, float64(h.world.Width())/math.Abs(vector.X))
	}
	if vector.Y != 0 {
		reach = min(reach, float64(h.world.Height())/math.Abs(vector.Y))
	}
	if math.IsInf(reach, 1) {
		reach = 0
	}

	return geom.Seg(ray.Origin, ray.PointAt(reach))
}

// reports reports whether the touching images are the ones their keys are reported for.
//
// A way two boxes meet is found in up to two pairs of images: its own, and both moved back across
// one edge more, which is skipped. A box wider than half the world can meet another in several
// ways, so only the first of ways that touches is reported, the keys taken in the order their own
// images were stored.
func (h *WrappedHash[K, T]) reports(a, b image[K]) bool {
	if a.key == b.key || a.shift&b.shift != 0 {
		return false
	}
	if a.shift == 0 && b.shift == 0 {
		return true
	}

	if h.images.keys[image[K]{a.key, 0}] > h.images.keys[image[K]{b.key, 0}] {
		a, b = b, a
	}

	current := way{a.shift, b.shift}
	for _, earlier := range ways {
		if earlier == current {
			break
		}
		if h.touch(image[K]{a.key, earlier.a}, image[K]{b.key, earlier.b}) {
			return false
		}
	}

	return true
}

// touch reports whether both images are stored and their boxes touch.
func (h *WrappedHash[K, T]) touch(a, b image[K]) bool {
	boxA, okA := h.images.Get(a)
	boxB, okB := h.images.Get(b)

	return okA && okB && boxA.IntersectsBox(boxB)
}

// image is one copy of a stored key's box, the key's own where its shift is zero.
type image[K comparable] struct {
	key   K
	shift shift
}

// shift is the edges of the world an image is moved back across, a bit for each axis.
type shift uint8

const (
	// shiftX moves the image back by the width of the world.
	shiftX shift = 1 << iota
	// shiftY moves the image back by the height of the world.
	shiftY
	// shifts is the number of shifts, one for each set of the edges.
	shifts
)

// way is one way two images can meet, the shift of each, with no edge in common: one offset of the
// second box from the first.
type way struct {
	a, b shift
}

// ways are every way two images can meet, in the order reports takes them, the images as they are
// first.
var ways = [...]way{
	{0, 0}, {0, shiftY}, {shiftY, 0},
	{0, shiftX}, {0, shiftX | shiftY}, {shiftY, shiftX},
	{shiftX, 0}, {shiftX, shiftY}, {shiftX | shiftY, 0},
}
