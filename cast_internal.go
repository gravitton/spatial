package spatial

import (
	geom "github.com/gravitton/geometry"
)

// cast is the walk of the points of the ray at t from from to to, clipped to the occupied cells
// grown by the margin.
//
// The walk takes the rows in the order the cast crosses them, and in each row the columns the cast
// passes within the margin, in the order it passes them. Every row's columns lie on the far side of
// the previous row's in both bounds, so the rows where the walk crosses the cells of a key are
// consecutive; that lets enters find the first walked cell of a key from the current and previous
// row alone.
type cast struct {
	ray      geom.Ray[float64]
	from, to float64
	margin   float64
	size     float64
	columns  span
	first    int
	last     int
	step     int
}

// newCast returns the walk of the points of the ray at t from zero to reach over the occupied
// cells, and false where the cast misses them. The magnitude is that of the cast as geom takes it,
// which the margin is grown to.
func newCast[T geom.Number](ray geom.Ray[float64], reach, magnitude, size float64, occupied cellBox) (cast, bool) {
	if occupied.isEmpty() {
		return cast{}, false
	}

	bounds := occupied.bounds(size)
	low, high := bounds.Min, bounds.Max

	magnitude = max(magnitude, magnitudeOf(low, high))

	c := cast{
		ray:     ray,
		to:      reach,
		margin:  max(tolerance[T](magnitude), tolerance[float64](magnitude)),
		size:    size,
		columns: span{occupied.min.column, occupied.max.column},
	}

	if ray.Vector == (geom.Vector[float64]{}) {
		c.to = 0
	}

	if !c.clip(ray.Origin.X, ray.Vector.X, low.X, high.X) || !c.clip(ray.Origin.Y, ray.Vector.Y, low.Y, high.Y) {
		return cast{}, false
	}

	minY, maxY := along(ray.Origin.Y, ray.Vector.Y, c.from, c.to)
	minRow := geom.Clamp(axisIndex(minY-c.margin, size), occupied.min.row, occupied.max.row)
	maxRow := geom.Clamp(axisIndex(maxY+c.margin, size), occupied.min.row, occupied.max.row)

	c.first, c.last, c.step = minRow, maxRow, 1
	if ray.Vector.Y < 0 {
		c.first, c.last, c.step = maxRow, minRow, -1
	}

	return c, true
}

// clip narrows the parameters to those whose coordinate on one axis lies from low to high, grown by
// the margin, and reports whether any are left.
func (c *cast) clip(origin, direction, low, high float64) bool {
	low, high = low-c.margin, high+c.margin

	if direction == 0 {
		return low <= origin && origin <= high
	}

	from, to := within(origin, direction, low, high)
	c.from, c.to = max(c.from, from), min(c.to, to)

	return c.from <= c.to
}

// within returns the parameters, in order, between which origin + t·direction lies from low to
// high, for a direction that is not zero.
func within(origin, direction, low, high float64) (from, to float64) {
	tLow, tHigh := (low-origin)/direction, (high-origin)/direction

	return min(tLow, tHigh), max(tLow, tHigh)
}

// along returns the coordinates, low to high, that origin + t·direction takes on one axis for t
// from from to to: the inverse of within.
func along(origin, direction, from, to float64) (low, high float64) {
	a, b := origin+float64(from*direction), origin+float64(to*direction)

	return min(a, b), max(a, b)
}

// row returns the columns the walk passes in the row: those within the margin of the cast where it
// lies within the margin of the row, clipped to the occupied columns. Every row of the walk meets
// that part of the cast, the first and last by the margin they were taken with.
func (c *cast) row(y int) span {
	from, to := c.from, c.to

	if c.ray.Vector.Y != 0 {
		low, high := c.edge(y)-c.margin, c.edge(y+1)+c.margin
		rowFrom, rowTo := within(c.ray.Origin.Y, c.ray.Vector.Y, low, high)
		from, to = max(from, rowFrom), min(to, rowTo)
	}

	low, high := along(c.ray.Origin.X, c.ray.Vector.X, from, to)
	first := axisIndex(low-c.margin, c.size)
	last := axisIndex(high+c.margin, c.size)

	return span{max(first, c.columns.min), min(last, c.columns.max)}
}

// edge returns the coordinate of the low edge of the cells at the index, along either axis.
func (c *cast) edge(index int) float64 {
	return float64(float64(index) * c.size)
}

// cells calls visit with every cell the walk passes in the row, in the order it passes them, until
// visit returns false, and reports whether it never did.
func (c *cast) cells(y int, columns span, visit func(cell) bool) bool {
	if c.ray.Vector.X < 0 {
		for x := columns.max; x >= columns.min; x-- {
			if !visit(cell{x, y}) {
				return false
			}
		}

		return true
	}

	for x := columns.min; x <= columns.max; x++ {
		if !visit(cell{x, y}) {
			return false
		}
	}

	return true
}

// enters reports whether the cell the walk is at is the first it passes of a key's cells: the walk
// passes none of them in the previous row's columns, and the cell is the first of them in the
// columns of its own row.
func (c *cast) enters(cells cellBox, at cell, columns, previous span) bool {
	previousRow := at.row - c.step
	if cells.min.row <= previousRow && previousRow <= cells.max.row && previous.overlaps(cells.min.column, cells.max.column) {
		return false
	}

	if c.ray.Vector.X < 0 {
		return at.column == min(columns.max, cells.max.column)
	}

	return at.column == max(columns.min, cells.min.column)
}

// span is the columns from min to max inclusive; one with min past max is empty.
type span struct {
	min, max int
}

// noSpan is the empty span.
var noSpan = span{1, 0}

// overlaps reports whether the span holds a column from first to last.
func (s span) overlaps(first, last int) bool {
	return max(s.min, first) <= min(s.max, last)
}
