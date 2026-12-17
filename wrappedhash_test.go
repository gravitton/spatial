package spatial_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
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

func TestWrappedHash_CellSize(t *testing.T) {
	assert.Equal(t, NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60))).CellSize(), 10)
}

func TestWrappedHash_Set(t *testing.T) {
	world := geom.BoxFromSize(geom.Sz(100, 60))

	t.Run("wraps a box outside the world into it", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(210, -50), geom.Pt(215, -45)))
		h.Set(2, geom.Bx(geom.Pt(12, 12), geom.Pt(14, 14)))

		assertPairs(t, h.Pairs(), []Pair[int]{{1, 2}})
	})
	t.Run("puts the corners of the box in order", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Box[int]{Min: geom.Pt(105, 20), Max: geom.Pt(95, 10)})
		h.Set(2, geom.Bx(geom.Pt(2, 12), geom.Pt(6, 16)))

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
	t.Run("allocates nothing moving within cells already used, across an edge too", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		a, b := geom.Bx(geom.Pt(41, 21), geom.Pt(44, 24)), geom.Bx(geom.Pt(97, 57), geom.Pt(103, 63))
		h.Set(1, a)
		h.Set(1, b)
		h.Set(1, a)

		assert.Allocates(t, func() {
			h.Set(1, b)
			h.Set(1, a)
		}, 0)
	})
}

func BenchmarkWrappedHash_Set(b *testing.B) {
	h, boxes := benchmarkWrappedHash()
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
	t.Run("removes every key", func(t *testing.T) {
		h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
		h.Set(1, geom.Bx(geom.Pt(95, 10), geom.Pt(105, 20)))
		h.Set(2, geom.Bx(geom.Pt(2, 12), geom.Pt(6, 16)))
		h.Clear()
		h.Set(3, geom.Bx(geom.Pt(1, 12), geom.Pt(3, 16)))

		assert.Empty(t, h.Pairs())
	})
	t.Run("leaves nothing of the changes before it", func(t *testing.T) {
		world := geom.BoxFromSize(geom.Sz(100.0, 60))
		cleared, fresh := NewWrappedHash[int](10.0, world), NewWrappedHash[int](10.0, world)
		rng := rand.New(rand.NewPCG(11, 12))
		for range 300 {
			cleared.Set(rng.IntN(50), randomBox(rng, 10.0))
			cleared.Delete(rng.IntN(50))
		}
		cleared.Clear()
		for key := range 100 {
			box := randomBox(rng, 10.0)
			cleared.Set(key, box)
			fresh.Set(key, box)
		}

		assert.Equal(t, cleared.Pairs(), fresh.Pairs())
		assert.Equal(t, cleared.QueryBox(world), fresh.QueryBox(world))
	})
}

func TestWrappedHash_Get(t *testing.T) {
	h := NewWrappedHash[string](10.0, geom.BoxFromSize(geom.Sz(100.0, 60)))
	h.Set("a", geom.Bx(geom.Pt(195.0, 10), geom.Pt(205.0, 20)))
	h.Set("b", geom.Bx(geom.Pt(math.NaN(), 10), geom.Pt(20.0, 20)))

	t.Run("returns the box as Set placed it", func(t *testing.T) {
		box, ok := h.Get("a")
		assert.True(t, ok)
		assert.Equal(t, box, geom.Bx(geom.Pt(95.0, 10), geom.Pt(105.0, 20)))
	})
	t.Run("returns false for a key not stored", func(t *testing.T) {
		box, ok := h.Get("b")
		assert.False(t, ok)
		assert.Equal(t, box, geom.Box[float64]{})
	})
}

func TestWrappedHash_Len(t *testing.T) {
	h := NewWrappedHash[int](10.0, geom.BoxFromSize(geom.Sz(100.0, 60)))
	h.Set(1, geom.Bx(geom.Pt(95.0, 55), geom.Pt(105.0, 65)))
	h.Set(2, geom.Bx(geom.Pt(1.0, 1), geom.Pt(4.0, 4)))
	h.Set(1, geom.Bx(geom.Pt(-5.0, -5), geom.Pt(5.0, 5)))
	h.Set(3, geom.Bx(geom.Pt(1.0, 1), geom.Pt(4.0, 4)))

	t.Run("counts each key once, across the edges too", func(t *testing.T) {
		assert.Equal(t, h.Len(), 3)
	})
	t.Run("counts no key deleted or set with a NaN coordinate", func(t *testing.T) {
		h.Delete(2)
		h.Delete(4)
		h.Set(3, geom.Bx(geom.Pt(math.NaN(), 1), geom.Pt(4.0, 4)))
		h.Set(5, geom.Bx(geom.Pt(math.Inf(1), 1), geom.Pt(4.0, 4)))

		assert.Equal(t, h.Len(), 1)
	})
	t.Run("counts nothing once cleared", func(t *testing.T) {
		h.Clear()

		assert.Equal(t, h.Len(), 0)
	})
}

func TestWrappedHash_All(t *testing.T) {
	h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
	h.Set(1, geom.Bx(geom.Pt(95, 55), geom.Pt(105, 65)))
	h.Set(2, geom.Bx(geom.Pt(-20, -20), geom.Pt(130, 80)))

	t.Run("yields every key once with its box as Set placed it", func(t *testing.T) {
		boxes := map[int]geom.Box[int]{}
		count := 0
		for key, box := range h.All() {
			boxes[key] = box
			count++
		}

		assert.Equal(t, count, 2)
		assert.Equal(t, boxes[1], geom.Bx(geom.Pt(95, 55), geom.Pt(105, 65)))
		assert.Equal(t, boxes[2], geom.Bx(geom.Pt(80, 40), geom.Pt(230, 140)))
	})
	t.Run("stops early", func(t *testing.T) {
		count := 0
		for range h.All() {
			count++
			break
		}

		assert.Equal(t, count, 1)
	})
}

func TestWrappedHash_QueryBox(t *testing.T) {
	h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
	h.Set(1, geom.Bx(geom.Pt(95, 10), geom.Pt(105, 20)))
	h.Set(2, geom.Bx(geom.Pt(40, 55), geom.Pt(44, 62)))
	h.Set(3, geom.Bx(geom.Pt(-20, 30), geom.Pt(130, 32)))
	h.Set(4, geom.Bx(geom.Pt(40, 20), geom.Pt(44, 24)))

	t.Run("returns the keys whose box touches the given one", func(t *testing.T) {
		assert.EqualUnordered(t, h.QueryBox(geom.Bx(geom.Pt(42, 22), geom.Pt(48, 31))), []int{3, 4})
	})
	t.Run("returns the keys across an edge", func(t *testing.T) {
		assert.EqualUnordered(t, h.QueryBox(geom.Bx(geom.Pt(1, 12), geom.Pt(3, 14))), []int{1})
		assert.EqualUnordered(t, h.QueryBox(geom.Bx(geom.Pt(41, 0), geom.Pt(43, 1))), []int{2})
		assert.EqualUnordered(t, h.QueryBox(geom.Bx(geom.Pt(141, 60), geom.Pt(143, 61))), []int{2})
	})
	t.Run("returns a key once where the box meets several copies of it", func(t *testing.T) {
		assert.EqualUnordered(t, h.QueryBox(geom.Bx(geom.Pt(-50, 25), geom.Pt(250, 35))), []int{3})
	})
	t.Run("returns nothing for a box with a NaN or infinite coordinate", func(t *testing.T) {
		h := NewWrappedHash[int](10.0, geom.BoxFromSize(geom.Sz(100.0, 60)))
		h.Set(1, geom.Bx(geom.Pt(10.0, 10), geom.Pt(20.0, 20)))

		assert.Empty(t, h.QueryBox(geom.Bx(geom.Pt(math.NaN(), 10), geom.Pt(20.0, 20))))
		assert.Empty(t, h.QueryBox(geom.Bx(geom.Pt(math.Inf(-1), 10), geom.Pt(20.0, 20))))
	})
	t.Run("agrees with a scan over every copy of a box", func(t *testing.T) {
		forEachWrappedType(t, func(t *testing.T, f fixture) {
			for range 300 {
				f.checkBox(t, randomBox(f.rng, f.cellSize))
			}
		})
	})
}

func TestWrappedHash_AppendQueryBox(t *testing.T) {
	h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
	h.Set(1, geom.Bx(geom.Pt(95, 10), geom.Pt(105, 20)))
	h.Set(2, geom.Bx(geom.Pt(2, 12), geom.Pt(6, 16)))
	box := geom.Bx(geom.Pt(0, 10), geom.Pt(3, 14))

	t.Run("appends the keys of QueryBox", func(t *testing.T) {
		keys := h.AppendQueryBox([]int{7}, box)
		assert.Equal(t, keys[0], 7)
		assert.EqualUnordered(t, keys[1:], h.QueryBox(box))
	})
	t.Run("allocates nothing with room", func(t *testing.T) {
		dst := make([]int, 0, 8)
		assert.Allocates(t, func() {
			sinkKeys = h.AppendQueryBox(dst, box)
		}, 0)
	})
}

func BenchmarkWrappedHash_AppendQueryBox(b *testing.B) {
	h, boxes := benchmarkWrappedHash()
	var dst []int
	for i := 0; b.Loop(); i++ {
		dst = h.AppendQueryBox(dst[:0], boxes[i%len(boxes)].Translate(geom.Vec(20.0, 20)))
	}
	sinkKeys = dst
}

func TestWrappedHash_QueryPoint(t *testing.T) {
	h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
	h.Set(1, geom.Bx(geom.Pt(0, 0), geom.Pt(10, 10)))
	h.Set(2, geom.Bx(geom.Pt(95, 55), geom.Pt(105, 65)))

	t.Run("returns the keys whose box contains the point", func(t *testing.T) {
		assert.EqualUnordered(t, h.QueryPoint(geom.Pt(5, 5)), []int{1, 2})
		assert.EqualUnordered(t, h.QueryPoint(geom.Pt(97, 57)), []int{2})
		assert.Empty(t, h.QueryPoint(geom.Pt(50, 30)))
	})
	t.Run("returns the keys of the point wrapped into the world", func(t *testing.T) {
		assert.EqualUnordered(t, h.QueryPoint(geom.Pt(205, -55)), []int{1, 2})
		assert.EqualUnordered(t, h.QueryPoint(geom.Pt(100, 60)), []int{1, 2})
	})
	t.Run("agrees with a scan over every copy of a box", func(t *testing.T) {
		forEachWrappedType(t, func(t *testing.T, f fixture) {
			for range 300 {
				f.checkPoint(t, randomPoint(f.rng, f.cellSize))
			}
		})
	})
}

func TestWrappedHash_AppendQueryPoint(t *testing.T) {
	h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
	h.Set(1, geom.Bx(geom.Pt(95, 55), geom.Pt(105, 65)))

	t.Run("appends the keys of QueryPoint", func(t *testing.T) {
		assert.Equal(t, h.AppendQueryPoint([]int{7}, geom.Pt(2, 2)), []int{7, 1})
	})
	t.Run("allocates nothing with room", func(t *testing.T) {
		dst := make([]int, 0, 8)
		assert.Allocates(t, func() {
			sinkKeys = h.AppendQueryPoint(dst, geom.Pt(2, 2))
		}, 0)
	})
}

func TestWrappedHash_QuerySegment(t *testing.T) {
	h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
	h.Set(1, geom.Bx(geom.Pt(20, 0), geom.Pt(30, 10)))
	h.Set(2, geom.Bx(geom.Pt(70, 0), geom.Pt(80, 10)))
	h.Set(3, geom.Bx(geom.Pt(40, 50), geom.Pt(50, 62)))

	t.Run("returns the keys whose box the segment meets", func(t *testing.T) {
		assert.EqualUnordered(t, slices.Collect(h.QuerySegment(geom.Seg(geom.Pt(10, 5), geom.Pt(60, 5)))), []int{1})
	})
	t.Run("returns the keys across an edge", func(t *testing.T) {
		assert.EqualUnordered(t, slices.Collect(h.QuerySegment(geom.Seg(geom.Pt(90, 5), geom.Pt(125, 5)))), []int{1})
		assert.EqualUnordered(t, slices.Collect(h.QuerySegment(geom.Seg(geom.Pt(10, 5), geom.Pt(-25, 5)))), []int{2})
		assert.EqualUnordered(t, slices.Collect(h.QuerySegment(geom.Seg(geom.Pt(45, 20), geom.Pt(45, -5)))), []int{3})
	})
	t.Run("returns a key once where the segment crosses the world several times", func(t *testing.T) {
		assert.EqualUnordered(t, slices.Collect(h.QuerySegment(geom.Seg(geom.Pt(0, 5), geom.Pt(450, 5)))), []int{1, 2})
	})
	t.Run("returns nothing for a segment with a NaN or infinite coordinate", func(t *testing.T) {
		h := NewWrappedHash[int](10.0, geom.BoxFromSize(geom.Sz(100.0, 60)))
		h.Set(1, geom.Bx(geom.Pt(10.0, 10), geom.Pt(20.0, 20)))

		assert.Empty(t, slices.Collect(h.QuerySegment(geom.Seg(geom.Pt(math.NaN(), 15), geom.Pt(30.0, 15)))))
		assert.Empty(t, slices.Collect(h.QuerySegment(geom.Seg(geom.Pt(0.0, 15), geom.Pt(math.Inf(1), 15)))))
	})
	t.Run("stops early", func(t *testing.T) {
		count := 0
		for range h.QuerySegment(geom.Seg(geom.Pt(0, 5), geom.Pt(450, 5))) {
			count++
			break
		}

		assert.Equal(t, count, 1)
	})
	t.Run("agrees with a scan over every copy of a box", func(t *testing.T) {
		forEachWrappedType(t, func(t *testing.T, f fixture) {
			for range 300 {
				f.checkSegment(t, randomSegment(f.rng, f.cellSize))
			}
		})
	})
}

func TestWrappedHash_AppendQuerySegment(t *testing.T) {
	h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
	h.Set(1, geom.Bx(geom.Pt(20, 0), geom.Pt(30, 10)))
	h.Set(2, geom.Bx(geom.Pt(70, 0), geom.Pt(80, 10)))
	segment := geom.Seg(geom.Pt(60, 5), geom.Pt(125, 5))

	t.Run("appends the keys of QuerySegment", func(t *testing.T) {
		keys := h.AppendQuerySegment([]int{7}, segment)
		assert.Equal(t, keys[0], 7)
		assert.EqualUnordered(t, keys[1:], slices.Collect(h.QuerySegment(segment)))
	})
	t.Run("allocates nothing with room", func(t *testing.T) {
		dst := make([]int, 0, 8)
		assert.Allocates(t, func() {
			sinkKeys = h.AppendQuerySegment(dst, segment)
		}, 0)
	})
}

func BenchmarkWrappedHash_AppendQuerySegment(b *testing.B) {
	h, boxes := benchmarkWrappedHash()
	var dst []int
	for i := 0; b.Loop(); i++ {
		start := boxes[i%len(boxes)].Min
		dst = h.AppendQuerySegment(dst[:0], geom.Seg(start, start.Add(geom.Vec(150.0, 90))))
	}
	sinkKeys = dst
}

func TestWrappedHash_QueryRay(t *testing.T) {
	world := geom.BoxFromSize(geom.Sz(100, 60))
	h := NewWrappedHash[int](10, world)
	h.Set(1, geom.Bx(geom.Pt(50, 8), geom.Pt(52, 10)))
	h.Set(2, geom.Bx(geom.Pt(5, 14), geom.Pt(8, 16)))
	h.Set(3, geom.Bx(geom.Pt(80, 22), geom.Pt(82, 26)))

	t.Run("returns the keys the ray meets within one full wrap", func(t *testing.T) {
		assert.EqualUnordered(t, slices.Collect(h.QueryRay(geom.Ry(geom.Pt(10, 5), geom.Vec(10, 1)))), []int{1, 2})
	})
	t.Run("goes around once along an axis, back to its origin", func(t *testing.T) {
		h := NewWrappedHash[int](10, world)
		h.Set(1, geom.Bx(geom.Pt(55, 28), geom.Pt(58, 32)))
		h.Set(2, geom.Bx(geom.Pt(20, 28), geom.Pt(22, 32)))

		assert.EqualUnordered(t, slices.Collect(h.QueryRay(geom.Ry(geom.Pt(60, 30), geom.Vec(1, 0)))), []int{1, 2})
		assert.EqualUnordered(t, slices.Collect(h.QueryRay(geom.Ry(geom.Pt(21, 50), geom.Vec(0, -3)))), []int{2})
	})
	t.Run("is its origin alone for a ray of no vector", func(t *testing.T) {
		assert.EqualUnordered(t, slices.Collect(h.QueryRay(geom.Ry(geom.Pt(51, 9), geom.Vec(0, 0)))), []int{1})
	})
	t.Run("returns nothing for a ray with a NaN or infinite coordinate", func(t *testing.T) {
		h := NewWrappedHash[int](10.0, world.Float())
		h.Set(1, geom.Bx(geom.Pt(10.0, 10), geom.Pt(20.0, 20)))

		assert.Empty(t, slices.Collect(h.QueryRay(geom.Ry(geom.Pt(15.0, 15), geom.Vec(math.Inf(1), 0)))))
		assert.Empty(t, slices.Collect(h.QueryRay(geom.Ry(geom.Pt(15.0, 15), geom.Vec(math.NaN(), 1)))))
		assert.Empty(t, slices.Collect(h.QueryRay(geom.Ry(geom.Pt(math.NaN(), 15), geom.Vec(1.0, 0)))))
	})
	t.Run("stops early", func(t *testing.T) {
		count := 0
		for range h.QueryRay(geom.Ry(geom.Pt(10, 5), geom.Vec(10, 1))) {
			count++
			break
		}

		assert.Equal(t, count, 1)
	})
	t.Run("agrees with a scan over every copy of a box", func(t *testing.T) {
		forEachWrappedType(t, func(t *testing.T, f fixture) {
			for range 300 {
				f.checkRay(t, randomRay(f.rng, f.cellSize))
			}
		})
	})
}

func TestWrappedHash_AppendQueryRay(t *testing.T) {
	h := NewWrappedHash[int](10, geom.BoxFromSize(geom.Sz(100, 60)))
	h.Set(1, geom.Bx(geom.Pt(50, 8), geom.Pt(52, 10)))
	h.Set(2, geom.Bx(geom.Pt(5, 14), geom.Pt(8, 16)))
	ray := geom.Ry(geom.Pt(10, 5), geom.Vec(10, 1))

	t.Run("appends the keys of QueryRay", func(t *testing.T) {
		keys := h.AppendQueryRay([]int{7}, ray)
		assert.Equal(t, keys[0], 7)
		assert.EqualUnordered(t, keys[1:], slices.Collect(h.QueryRay(ray)))
	})
	t.Run("allocates nothing with room", func(t *testing.T) {
		dst := make([]int, 0, 8)
		assert.Allocates(t, func() {
			sinkKeys = h.AppendQueryRay(dst, ray)
		}, 0)
	})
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
		forEachWrappedType(t, func(t *testing.T, f fixture) {
			f.checkPairs(t)
		})
	})
	t.Run("agrees with a hash where no box reaches an edge", func(t *testing.T) {
		t.Run("int", func(t *testing.T) {
			assertUnwrapped[int](t, 8)
		})
		t.Run("float32", func(t *testing.T) {
			assertUnwrapped[float32](t, 1.5)
		})
		t.Run("float64", func(t *testing.T) {
			assertUnwrapped[float64](t, 1.5)
		})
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
	for b.Loop() {
		dst = h.AppendPairs(dst[:0])
	}
	sinkPairs = dst
}

func TestWrappedHash_order(t *testing.T) {
	a, b := replayedWrappedHashes()
	rng := rand.New(rand.NewPCG(7, 8))

	t.Run("returns the keys of a box in the same order for the same changes", func(t *testing.T) {
		for range 300 {
			query := randomBox(rng, 4.0)
			assert.Equal(t, a.QueryBox(query), b.QueryBox(query))
		}
	})
	t.Run("returns the keys of a segment in the same order for the same changes", func(t *testing.T) {
		for range 300 {
			query := randomSegment(rng, 4.0)
			assert.Equal(t, slices.Collect(a.QuerySegment(query)), slices.Collect(b.QuerySegment(query)))
		}
	})
	t.Run("returns the keys of a ray in the same order for the same changes", func(t *testing.T) {
		for range 300 {
			query := randomRay(rng, 4.0)
			assert.Equal(t, slices.Collect(a.QueryRay(query)), slices.Collect(b.QueryRay(query)))
		}
	})
	t.Run("returns the pairs in the same order for the same changes", func(t *testing.T) {
		assert.Equal(t, a.Pairs(), b.Pairs())
	})
}

func FuzzWrappedHash(f *testing.F) {
	f.Add(uint64(1), []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add(uint64(7), []byte{9, 9, 9, 1, 1, 1, 200, 3, 3})
	f.Fuzz(func(t *testing.T, seed uint64, ops []byte) {
		rng := rand.New(rand.NewPCG(seed, seed))
		world := wrappedWorld(4.0)
		h := NewWrappedHash[int](4.0, world)
		stored := map[int]geom.Box[float64]{}

		for _, op := range ops {
			key := int(op % 16)
			switch op % 6 {
			case 0, 1:
				box := randomBox(rng, 4.0)
				h.Set(key, box)
				storeWrapped(stored, key, box)
			case 2:
				h.Delete(key)
				delete(stored, key)
			case 3:
				query := randomBox(rng, 4.0)
				assert.EqualUnordered(t, h.QueryBox(query), scanWrappedKeys(stored, world, query.Canonical(), func(offset geom.Vector[float64], box geom.Box[float64]) bool {
					return box.IntersectsBox(query.Translate(offset))
				}))
			case 4:
				query := randomSegment(rng, 4.0)
				assert.EqualUnordered(t, slices.Collect(h.QuerySegment(query)), scanWrappedKeys(stored, world, query.Bounds(), func(offset geom.Vector[float64], box geom.Box[float64]) bool {
					return query.Translate(offset).IntersectsBox(box)
				}))
			default:
				assertPairs(t, h.Pairs(), scanWrappedPairs(stored, world))
			}
		}

		assert.Equal(t, h.Len(), len(stored))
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

func ExampleWrappedHash_AppendQueryBox() {
	world := geom.BoxFromSize(geom.Sz(100.0, 60))

	index := NewWrappedHash[string](16.0, world)
	index.Set("rock", geom.Bx(geom.Pt(4.0, 26), geom.Pt(12.0, 34)))
	index.Set("crystal", geom.Bx(geom.Pt(50.0, 28), geom.Pt(52.0, 32)))

	var keys []string
	blast := geom.Bx(geom.Pt(90.0, 20), geom.Pt(110.0, 40)) // over the right edge
	keys = index.AppendQueryBox(keys[:0], blast)
	fmt.Println(keys)

	// Output:
	// [rock]
}

func ExampleWrappedHash_QuerySegment() {
	world := geom.BoxFromSize(geom.Sz(100.0, 60))

	index := NewWrappedHash[string](16.0, world)
	index.Set("rock", geom.Bx(geom.Pt(4.0, 26), geom.Pt(12.0, 34)))
	index.Set("crystal", geom.Bx(geom.Pt(50.0, 28), geom.Pt(52.0, 32)))

	sight := geom.Seg(geom.Pt(80.0, 30), geom.Pt(120.0, 30))
	for key := range index.QuerySegment(sight) { // past the right edge, on from the left one
		fmt.Println(key)
	}

	// Output:
	// rock
}

// assertUnwrapped asserts that a wrapped hash and a hash given the same random boxes of the shared
// fixtures, every one within the world and reaching none of its edges, return the same pairs.
func assertUnwrapped[T geom.Number](t *testing.T, cellSize T) {
	t.Helper()

	rng := rand.New(rand.NewPCG(3, 4))
	reach := 10.5 * float64(cellSize)
	world := castBox[T](geom.BoxFromMinMax(geom.Pt(-reach, -reach), geom.Pt(reach, reach)))
	wrapped, plain := NewWrappedHash[int](cellSize, world), NewHash[int](cellSize)

	for range 600 {
		key := rng.IntN(300)
		box := castBox[T](randomBox(rng, float64(cellSize)))
		if inside := box.Canonical(); inside.Min.X <= world.Min.X || inside.Min.Y <= world.Min.Y || inside.Max.X >= world.Max.X || inside.Max.Y >= world.Max.Y {
			continue
		}

		wrapped.Set(key, box)
		plain.Set(key, box)
	}

	assertPairs(t, wrapped.Pairs(), plain.Pairs())
}

// forEachWrappedType runs the test on a fixture of a wrapped hash over int, float32 and float64.
func forEachWrappedType(t *testing.T, test func(t *testing.T, f fixture)) {
	t.Run("int", func(t *testing.T) {
		test(t, newWrappedFixture[int](8))
	})
	t.Run("float32", func(t *testing.T) {
		test(t, newWrappedFixture[float32](1.5))
	})
	t.Run("float64", func(t *testing.T) {
		test(t, newWrappedFixture[float64](1.5))
	})
}

// newWrappedFixture returns a fixture of a wrapped hash over T with the cell size, filled by Set
// and Delete with the random boxes of the shared fixtures over the world of wrappedWorld, its
// checks made against a scan of every copy of the boxes it stores.
func newWrappedFixture[T geom.Number](cellSize T) fixture {
	rng := rand.New(rand.NewPCG(1, 2))
	world := castBox[T](wrappedWorld(float64(cellSize)))
	h := NewWrappedHash[int](cellSize, world)
	stored := map[int]geom.Box[T]{}

	for range 600 {
		key := rng.IntN(300)
		if rng.IntN(5) == 0 {
			h.Delete(key)
			delete(stored, key)
			continue
		}

		box := castBox[T](randomBox(rng, float64(cellSize)))
		h.Set(key, box)
		storeWrapped(stored, key, box)
	}

	return fixture{
		rng:      rng,
		cellSize: float64(cellSize),
		checkBox: func(t *testing.T, box geom.Box[float64]) {
			query := castBox[T](box)
			assert.EqualUnordered(t, h.QueryBox(query), scanWrappedKeys(stored, world, query.Canonical(), func(offset geom.Vector[T], box geom.Box[T]) bool {
				return box.IntersectsBox(query.Translate(offset))
			}))
		},
		checkPoint: func(t *testing.T, point geom.Point[float64]) {
			query := castPoint[T](point)
			assert.EqualUnordered(t, h.QueryPoint(query), scanWrappedKeys(stored, world, geom.Box[T]{Min: query, Max: query}, func(offset geom.Vector[T], box geom.Box[T]) bool {
				return box.Contains(query.Add(offset))
			}))
		},
		checkSegment: func(t *testing.T, segment geom.Segment[float64]) {
			query := geom.Segment[T]{Start: castPoint[T](segment.Start), End: castPoint[T](segment.End)}
			assert.EqualUnordered(t, slices.Collect(h.QuerySegment(query)), scanWrappedKeys(stored, world, query.Bounds(), func(offset geom.Vector[T], box geom.Box[T]) bool {
				return query.Translate(offset).IntersectsBox(box)
			}))
		},
		checkRay: func(t *testing.T, ray geom.Ray[float64]) {
			query := geom.Ray[T]{Origin: castPoint[T](ray.Origin), Vector: geom.Vector[T](castPoint[T](geom.Point[float64](ray.Vector)))}
			expected := []int{}
			if query.Origin.IsFinite() && query.Vector.IsFinite() {
				wrap := oneWrap(query, world)
				expected = scanWrappedKeys(stored, world, wrap.Bounds(), func(offset geom.Vector[T], box geom.Box[T]) bool {
					return wrap.Translate(offset).IntersectsBox(box)
				})
			}

			assert.EqualUnordered(t, slices.Collect(h.QueryRay(query)), expected)
		},
		checkPairs: func(t *testing.T) {
			assertPairs(t, h.Pairs(), scanWrappedPairs(stored, world))
		},
	}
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
func replayedWrappedHashes() (*WrappedHash[int, float64], *WrappedHash[int, float64]) {
	rng := rand.New(rand.NewPCG(5, 6))
	world := wrappedWorld(4.0)
	a, b := NewWrappedHash[int](4.0, world), NewWrappedHash[int](4.0, world)

	for range 2000 {
		key := rng.IntN(300)
		if rng.IntN(5) == 0 {
			a.Delete(key)
			b.Delete(key)
			continue
		}

		box := randomBox(rng, 4.0)
		a.Set(key, box)
		b.Set(key, box)
	}

	return a, b
}

// wrappedWorld returns the world of the wrapped fixtures, a few cells on each axis and no multiple
// of the cell, so that the random boxes reach past it and wrap, and some are wider than half of it
// or the whole of it.
func wrappedWorld(cellSize float64) geom.Box[float64] {
	return geom.BoxFromMinMax(geom.Pt(-1.3*cellSize, 0.7*cellSize), geom.Pt(3.6*cellSize, 4.2*cellSize))
}

// oneWrap returns the ray as far as one full wrap of the world: until it has crossed a whole extent
// on the axis it moves fastest along, its origin alone where it does not move.
func oneWrap[T geom.Number](ray geom.Ray[T], world geom.Box[T]) geom.Segment[T] {
	width, height := float64(world.Width()), float64(world.Height())
	dx, dy := math.Abs(float64(ray.Vector.X)), math.Abs(float64(ray.Vector.Y))

	var reach float64
	switch {
	case dx == 0 && dy == 0:
		reach = 0
	case dx == 0:
		reach = height / dy
	case dy == 0:
		reach = width / dx
	default:
		reach = min(width/dx, height/dy)
	}

	return geom.Seg(ray.Origin, ray.PointAt(reach))
}

// storeWrapped stores the box for the key as Set keeps it: a box with a NaN or infinite
// coordinate is not stored.
func storeWrapped[T geom.Number](stored map[int]geom.Box[T], key int, box geom.Box[T]) {
	if !isFiniteBox(box) {
		delete(stored, key)

		return
	}

	stored[key] = box
}

// isFiniteBox reports whether every coordinate of the box is finite.
func isFiniteBox[T geom.Number](box geom.Box[T]) bool {
	return box.Min.IsFinite() && box.Max.IsFinite()
}

// scanWrappedKeys returns the stored keys whose box a region of the bounds meets: moved back into
// the world from a copy of the world it reaches, it meets a copy of the box within the world.
func scanWrappedKeys[T geom.Number](stored map[int]geom.Box[T], world, bounds geom.Box[T], meets func(offset geom.Vector[T], box geom.Box[T]) bool) []int {
	keys := []int{}
	if !isFiniteBox(bounds) {
		return keys
	}

	low, width, height := world.Min.Float(), world.Width(), world.Height()
	first := geom.Pt(int(math.Floor((float64(bounds.Min.X)-low.X)/float64(width)))-1, int(math.Floor((float64(bounds.Min.Y)-low.Y)/float64(height)))-1)
	last := geom.Pt(int(math.Floor((float64(bounds.Max.X)-low.X)/float64(width)))+1, int(math.Floor((float64(bounds.Max.Y)-low.Y)/float64(height)))+1)

	for key, box := range stored {
		met := false
		for y := first.Y; y <= last.Y; y++ {
			for x := first.X; x <= last.X; x++ {
				offset := geom.Vector[T]{X: -T(x) * width, Y: -T(y) * height}
				if !meets(offset, world) {
					continue
				}
				for _, c := range wrappedCopies(box, world) {
					met = met || c.IntersectsBox(world) && meets(offset, c)
				}
			}
		}
		if met {
			keys = append(keys, key)
		}
	}

	return keys
}

// scanWrappedPairs returns every pair of the stored keys where a copy of one box touches a copy of
// the other.
func scanWrappedPairs[T geom.Number](stored map[int]geom.Box[T], world geom.Box[T]) []Pair[int] {
	pairs := []Pair[int]{}
	for keyA, a := range stored {
		for keyB, b := range stored {
			if keyA < keyB && touchWrapped(wrappedCopies(a, world), wrappedCopies(b, world)) {
				pairs = append(pairs, Pair[int]{keyA, keyB})
			}
		}
	}

	return pairs
}

// touchWrapped reports whether a copy of one box touches a copy of the other that is not moved
// back across an edge it is: one copy for each offset of one box from the other.
func touchWrapped[T geom.Number](a, b [4]geom.Box[T]) bool {
	for i, copyA := range a {
		for j, copyB := range b {
			if i&j == 0 && copyA.IntersectsBox(copyB) {
				return true
			}
		}
	}

	return false
}

// wrappedCopies returns the box moved by whole extents of the world so that its Min lies in it,
// then that moved back by the width of the world, by its height and by both, so that the index of
// a copy has a bit for each axis it is moved back on: every copy that can touch another box so
// placed.
func wrappedCopies[T geom.Number](box geom.Box[T], world geom.Box[T]) [4]geom.Box[T] {
	box = box.Canonical()
	placed := world.WrapBox(box)
	width, height := world.Width(), world.Height()

	return [4]geom.Box[T]{
		placed,
		placed.Translate(geom.Vec(-width, 0)),
		placed.Translate(geom.Vec(0, -height)),
		placed.Translate(geom.Vec(-width, -height)),
	}
}
