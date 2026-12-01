package spatial

import (
	"fmt"

	geom "github.com/gravitton/geometry"
)

// shift is the edges of the world an image of a box is moved back across, a bit for each axis.
type shift uint8

const (
	// shiftX moves the image back by the width of the world.
	shiftX shift = 1 << iota
	// shiftY moves the image back by the height of the world.
	shiftY
	// shifts is the number of images a box can have, the one where it is set among them.
	shifts
)

// image is one copy of a stored key's box, the key's own where its shift is zero.
type image[K comparable] struct {
	key   K
	shift shift
}

// WrappedHash is a uniform spatial hash over a world whose opposite edges meet: a box reaching past
// an edge goes on from the edge across from it, and two keys touch where any copy of one box by
// whole extents of the world touches the other.
//
// The zero value is not usable; NewWrappedHash builds one.
type WrappedHash[K comparable, T geom.Number] struct {
	world  geom.Box[T]
	images *Hash[image[K], T]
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

// Set stores the key with the box, moved by whole extents of the world so that its Min lies in it,
// replacing the box it had. A box with a NaN or infinite coordinate is not stored, and the key
// touches nothing until it is set again.
func (h *WrappedHash[K, T]) Set(key K, box geom.Box[T]) {
	if !isFinite(box) {
		h.Delete(key)

		return
	}

	box = box.Canonical()
	placed := geom.BoxFromMin(h.world.Wrap(box.Min), box.Size())

	for s := range shifts {
		if moved := h.imageOf(placed, s); moved.IntersectsBox(h.world) {
			h.images.Set(image[K]{key, s}, moved)
		} else {
			h.images.Delete(image[K]{key, s})
		}
	}
}

// imageOf returns the box moved back across the edges of the shift.
func (h *WrappedHash[K, T]) imageOf(box geom.Box[T], s shift) geom.Box[T] {
	var offset geom.Vector[T]
	if s&shiftX != 0 {
		offset.X = -h.world.Width()
	}
	if s&shiftY != 0 {
		offset.Y = -h.world.Height()
	}

	return box.Translate(offset)
}

// Delete removes the key; a key not stored is ignored.
func (h *WrappedHash[K, T]) Delete(key K) {
	for s := range shifts {
		h.images.Delete(image[K]{key, s})
	}
}

// Clear removes every key.
func (h *WrappedHash[K, T]) Clear() {
	h.images.Clear()
}

// Pairs returns every pair of keys whose boxes touch across the edges of the world, each pair once
// in no particular order.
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

// reports reports whether a touching pair of images is the one their keys are reported for.
//
// Two boxes touch once for each way their images meet, and each way in up to two pairs of images:
// as the way has them, and both moved back across one edge more. The pair is reported at the
// first way of ways that touches, seen from the key whose own image was stored first, and only
// where neither image is moved back across an edge the other is; a box wider than half the world
// can meet another in more than one way.
func (h *WrappedHash[K, T]) reports(a, b image[K]) bool {
	if a.key == b.key || a.shift&b.shift != 0 {
		return false
	}
	if a.shift == 0 && b.shift == 0 {
		return true
	}

	if h.images.index[image[K]{a.key, 0}] > h.images.index[image[K]{b.key, 0}] {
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

// way is a way two images meet: the edges each is moved back across, never one both are.
type way struct {
	a, b shift
}

// ways are every way two images meet, in the order reports takes them, the images as they are
// first.
var ways = [...]way{
	{0, 0}, {0, shiftY}, {shiftY, 0},
	{0, shiftX}, {0, shiftX | shiftY}, {shiftY, shiftX},
	{shiftX, 0}, {shiftX, shiftY}, {shiftX | shiftY, 0},
}
