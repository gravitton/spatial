package spatial_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
	. "github.com/gravitton/spatial"
)

func TestNewWrappedHash(t *testing.T) {
	world := geom.BoxFromSize(geom.Sz(100, 60))

	t.Run("is empty", func(t *testing.T) {
		assert.Empty(t, NewWrappedHash[int](10, world).Pairs())
	})
	t.Run("takes a world with its corners in either order", func(t *testing.T) {
		h := NewWrappedHash[int](10, geom.Box[int]{Min: geom.Pt(100, 60), Max: geom.Pt(0, 0)})
		h.Set(1, geom.Bx(geom.Pt(95, 10), geom.Pt(105, 20)))
		h.Set(2, geom.Bx(geom.Pt(2, 12), geom.Pt(6, 16)))

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}})
	})
	t.Run("panics for a world without a positive and finite extent", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 0)))
		}, ErrInvalidWorld)
		assert.PanicsWith(t, func() {
			NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(0, 60)))
		}, ErrInvalidWorld)
		assert.PanicsWith(t, func() {
			NewWrappedHash[int](10.0, geom.BoxFromSize(geom.Sz(math.Inf(1), 60)))
		}, ErrInvalidWorld)
		assert.PanicsWith(t, func() {
			NewWrappedHash[int](10.0, geom.BoxFromSize(geom.Sz(math.NaN(), 60)))
		}, ErrInvalidWorld)
	})
	t.Run("panics for a cell size that is not positive and finite", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			NewWrappedHash[int](0, world)
		}, ErrInvalidCellSize)
	})
}

func TestWrappedHash_Set(t *testing.T) {
	world := geom.BoxFromSize(geom.Sz(100, 60))

	t.Run("wraps a box outside the world into it", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(210, -50), geom.Pt(215, -45)))
		h.Set(2, geom.Bx(geom.Pt(12, 12), geom.Pt(14, 14)))

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}})
	})
	t.Run("replaces the box the key had", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(95, 10), geom.Pt(105, 20)))
		h.Set(2, geom.Bx(geom.Pt(2, 12), geom.Pt(6, 16)))
		h.Set(1, geom.Bx(geom.Pt(40, 10), geom.Pt(50, 20)))

		assert.Empty(t, h.Pairs())
	})
	t.Run("keeps a box with a NaN or infinite coordinate out until it is set again", func(t *testing.T) {
		h := NewWrappedHash[int](10.0, world.Float())
		h.Set(1, geom.Bx(geom.Pt(10.0, 10), geom.Pt(20.0, 20)))
		h.Set(2, geom.Bx(geom.Pt(15.0, 15), geom.Pt(25.0, 25)))
		h.Set(1, geom.Bx(geom.Pt(math.NaN(), 10), geom.Pt(20.0, 20)))
		h.Set(3, geom.Bx(geom.Pt(math.Inf(-1), 10), geom.Pt(20.0, 20)))

		assert.Empty(t, h.Pairs())

		h.Set(1, geom.Bx(geom.Pt(10.0, 10), geom.Pt(20.0, 20)))

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}})
	})
}

func BenchmarkWrappedHash_Set(b *testing.B) {
	h, boxes := benchmarkWrappedHash()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		n := i % len(boxes)
		h.Set(n, boxes[n].Translate(geom.Vec(float64(i%7), 3)))
	}
}

func TestWrappedHash_Delete(t *testing.T) {
	world := geom.BoxFromSize(geom.Sz(100, 60))

	t.Run("removes the key from every edge it crosses", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(95, 55), geom.Pt(105, 65)))
		h.Set(2, geom.Bx(geom.Pt(2, 2), geom.Pt(4, 4)))
		h.Set(3, geom.Bx(geom.Pt(96, 2), geom.Pt(98, 4)))
		h.Delete(1)

		assert.Empty(t, h.Pairs())
	})
	t.Run("ignores a key not stored", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(10, 10), geom.Pt(20, 20)))
		h.Set(2, geom.Bx(geom.Pt(15, 15), geom.Pt(25, 25)))
		h.Delete(3)

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}})
	})
}

func TestWrappedHash_Clear(t *testing.T) {
	h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
	h.Set(1, geom.Bx(geom.Pt(95, 10), geom.Pt(105, 20)))
	h.Set(2, geom.Bx(geom.Pt(2, 12), geom.Pt(6, 16)))
	h.Clear()
	h.Set(3, geom.Bx(geom.Pt(1, 12), geom.Pt(3, 16)))

	assert.Empty(t, h.Pairs())
}

func TestWrappedHash_Pairs(t *testing.T) {
	world := geom.BoxFromSize(geom.Sz(100, 60))

	t.Run("returns the pairs that touch within the world", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(10, 10), geom.Pt(20, 20)))
		h.Set(2, geom.Bx(geom.Pt(20, 20), geom.Pt(30, 30)))
		h.Set(3, geom.Bx(geom.Pt(50, 50), geom.Pt(55, 55)))

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}})
	})
	t.Run("returns the pairs that touch across an edge", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(95, 10), geom.Pt(105, 20)))
		h.Set(2, geom.Bx(geom.Pt(2, 12), geom.Pt(6, 16)))
		h.Set(3, geom.Bx(geom.Pt(40, 58), geom.Pt(44, 62)))
		h.Set(4, geom.Bx(geom.Pt(42, 1), geom.Pt(43, 3)))

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}, {3, 4}})
	})
	t.Run("returns the pairs that touch across a corner", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(98, 58), geom.Pt(102, 62)))
		h.Set(2, geom.Bx(geom.Pt(1, 1), geom.Pt(3, 3)))
		h.Set(3, geom.Bx(geom.Pt(1, 57), geom.Pt(3, 59)))
		h.Set(4, geom.Bx(geom.Pt(97, 1), geom.Pt(99, 3)))

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}, {1, 3}, {1, 4}})
	})
	t.Run("returns a pair across an edge where both boxes cross it once", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(95, 10), geom.Pt(105, 20)))
		h.Set(2, geom.Bx(geom.Pt(98, 15), geom.Pt(103, 25)))

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}})
	})
	t.Run("returns a box wider than half the world once where it meets another on both sides", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(10, 10), geom.Pt(80, 20)))
		h.Set(2, geom.Bx(geom.Pt(85, 12), geom.Pt(110, 14)))

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}})
	})
	t.Run("never pairs a box wider than the world with itself", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(-20, -20), geom.Pt(130, 80)))
		h.Set(2, geom.Bx(geom.Pt(30, 30), geom.Pt(32, 32)))

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}})
	})
	t.Run("agrees with a scan over every copy of a box", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(3, 4))
		for range 50 {
			h := NewWrappedHash[int](8, wrappedWorld)
			stored := map[int]geom.Box[int]{}
			for key := range 40 {
				box := randomWrappedBox(rng)
				h.Set(key, box)
				stored[key] = box
			}

			assertPairs(t, h.Pairs(), scanWrappedPairs(stored))
		}
	})
}

func TestWrappedHash_AppendPairs(t *testing.T) {
	h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
	h.Set(1, geom.Bx(geom.Pt(95, 10), geom.Pt(105, 20)))
	h.Set(2, geom.Bx(geom.Pt(2, 12), geom.Pt(6, 16)))
	h.Set(3, geom.Bx(geom.Pt(10, 10), geom.Pt(20, 20)))
	h.Set(4, geom.Bx(geom.Pt(15, 15), geom.Pt(25, 25)))

	t.Run("appends the pairs of Pairs", func(t *testing.T) {
		pairs := h.AppendPairs([]Pair[int]{{7, 8}})
		assert.Equal(t, pairs[0], Pair[int]{7, 8})
		assertPairs(t, pairs[1:], h.Pairs())
	})
	t.Run("allocates nothing with room", func(t *testing.T) {
		dst := make([]Pair[int], 0, 8)
		assert.Allocates(t, func() {
			sinkPairs = h.AppendPairs(dst)
		}, 0)
	})
}

func BenchmarkWrappedHash_AppendPairs(b *testing.B) {
	h, _ := benchmarkWrappedHash()
	var dst []Pair[int]
	b.ResetTimer()
	for b.Loop() {
		dst = h.AppendPairs(dst[:0])
	}
	sinkPairs = dst
}

func TestWrappedHash_order(t *testing.T) {
	a, b := replayedWrappedHashes()

	assert.Equal(t, a.Pairs(), b.Pairs())
}

func FuzzWrappedHash(f *testing.F) {
	f.Add(uint64(1), []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add(uint64(7), []byte{9, 9, 9, 1, 1, 1, 200, 3, 3})
	f.Fuzz(func(t *testing.T, seed uint64, ops []byte) {
		rng := rand.New(rand.NewPCG(seed, seed))
		h := NewWrappedHash[int](8, wrappedWorld)
		stored := map[int]geom.Box[int]{}

		for _, op := range ops {
			key := int(op % 16)
			switch op % 4 {
			case 0, 1:
				box := randomWrappedBox(rng)
				h.Set(key, box)
				stored[key] = box
			case 2:
				h.Delete(key)
				delete(stored, key)
			default:
				assertPairs(t, h.Pairs(), scanWrappedPairs(stored))
			}
		}
	})
}

func ExampleWrappedHash() {
	world := geom.BoxFromSize(geom.Sz(100.0, 60))

	index := NewWrappedHash[string](16.0, world)
	index.Set("ship", geom.Bx(geom.Pt(96.0, 28), geom.Pt(102.0, 34)))
	index.Set("rock", geom.Bx(geom.Pt(1.0, 30), geom.Pt(9.0, 38)))
	index.Set("crystal", geom.Bx(geom.Pt(50.0, 30), geom.Pt(52.0, 32)))

	for _, pair := range index.Pairs() {
		fmt.Println(min(pair.A, pair.B), max(pair.A, pair.B))
	}

	// Output:
	// rock ship
}

// benchmarkWrappedHash returns a hash of 300 boxes over a world they fill evenly, some across its
// edges, and the boxes.
func benchmarkWrappedHash() (*WrappedHash[int, float64], []geom.Box[float64]) {
	rng := rand.New(rand.NewPCG(1, 2))
	world := geom.BoxFromSize(geom.Sz(1600.0, 900.0))
	h := NewWrappedHash[int](64.0, world)
	boxes := make([]geom.Box[float64], 300)
	for i := range boxes {
		boxes[i] = geom.BoxFromMin(geom.Pt(rng.Float64()*1600, rng.Float64()*900), geom.Sz(40.0, 40.0))
		h.Set(i, boxes[i])
	}

	return h, boxes
}

// replayedWrappedHashes returns two hashes given the same changes, some across the edges.
func replayedWrappedHashes() (*WrappedHash[int, int], *WrappedHash[int, int]) {
	a, b := NewWrappedHash[int](8, wrappedWorld), NewWrappedHash[int](8, wrappedWorld)
	rng := rand.New(rand.NewPCG(5, 6))
	for range 400 {
		key, box := rng.IntN(60), randomWrappedBox(rng)
		if rng.IntN(5) == 0 {
			a.Delete(key)
			b.Delete(key)
			continue
		}
		a.Set(key, box)
		b.Set(key, box)
	}

	return a, b
}

// randomWrappedBox returns a box anywhere within two worlds of the world, mostly small, sometimes
// of no extent, and sometimes wider than half the world or the whole of it.
func randomWrappedBox(rng *rand.Rand) geom.Box[int] {
	width, height := wrappedWorld.Width(), wrappedWorld.Height()
	at := geom.Pt(rng.IntN(5*width)-2*width, rng.IntN(5*height)-2*height)

	switch rng.IntN(8) {
	case 0:
		return geom.BoxFromMin(at, geom.Sz(0, 0))
	case 1:
		return geom.BoxFromMin(at, geom.Sz(width/2+rng.IntN(width), rng.IntN(12)))
	case 2:
		return geom.BoxFromMin(at, geom.Sz(rng.IntN(12), height+rng.IntN(height)))
	default:
		return geom.BoxFromMin(at, geom.Sz(rng.IntN(12), rng.IntN(12)))
	}
}

// scanWrappedPairs returns every pair of the stored keys whose boxes touch across the edges of
// the world: where a copy of one box, moved by whole extents of the world, touches the other.
func scanWrappedPairs(stored map[int]geom.Box[int]) []Pair[int] {
	width, height := wrappedWorld.Width(), wrappedWorld.Height()

	var pairs []Pair[int]
	for keyA, a := range stored {
		for keyB, b := range stored {
			if keyA >= keyB {
				continue
			}

			touch := false
			for x := geom.FloorDiv(a.Min.X-b.Max.X, width); x <= geom.FloorDiv(a.Max.X-b.Min.X, width)+1; x++ {
				for y := geom.FloorDiv(a.Min.Y-b.Max.Y, height); y <= geom.FloorDiv(a.Max.Y-b.Min.Y, height)+1; y++ {
					touch = touch || a.IntersectsBox(b.Translate(geom.Vec(x*width, y*height)))
				}
			}
			if touch {
				pairs = append(pairs, Pair[int]{keyA, keyB})
			}
		}
	}

	return pairs
}

// wrappedWorld is the world of the wrapped fixtures, of a size that is no multiple of their cells.
var wrappedWorld = geom.BoxFromMinMax(geom.Pt(-30, 10), geom.Pt(50, 70))
