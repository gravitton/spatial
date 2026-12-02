package spatial

import (
	"math"

	geom "github.com/gravitton/geometry"
)

// cell is a cell by its column and row.
type cell = geom.Point[int]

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
var noCells = cellBox{geom.Pt(1, 1), geom.Pt(0, 0)}

// isEmpty reports whether the box holds no cell.
func (r cellBox) isEmpty() bool {
	return r.min.X > r.max.X || r.min.Y > r.max.Y
}

// contains reports whether the cell is in the box.
func (r cellBox) contains(c cell) bool {
	return r.min.X <= c.X && c.X <= r.max.X && r.min.Y <= c.Y && c.Y <= r.max.Y
}

// area returns the number of cells in a box that is not empty.
func (r cellBox) area() int64 {
	return (int64(r.max.X) - int64(r.min.X) + 1) * (int64(r.max.Y) - int64(r.min.Y) + 1)
}

// at returns the n-th cell of the box, row by row from its min.
func (r cellBox) at(n int64) cell {
	width := int64(r.max.X - r.min.X + 1)

	return geom.Pt(r.min.X+int(n%width), r.min.Y+int(n/width))
}

// isLarge reports whether a key over the box is kept out of the cells: it is spread over more
// than largeCells, or reaches a clamped outermost cell, where its true extent is unknown.
func (r cellBox) isLarge() bool {
	return r.area() > largeCells || r.min.X == -maxCell || r.min.Y == -maxCell || r.max.X == maxCell || r.max.Y == maxCell
}

// clip returns the cells in both boxes, and false where there are none.
func (r cellBox) clip(other cellBox) (cellBox, bool) {
	common := cellBox{
		geom.Pt(max(r.min.X, other.min.X), max(r.min.Y, other.min.Y)),
		geom.Pt(min(r.max.X, other.max.X), min(r.max.Y, other.max.Y)),
	}

	return common, !common.isEmpty()
}

// union returns the smallest box holding both.
func (r cellBox) union(other cellBox) cellBox {
	if r.isEmpty() {
		return other
	}

	return cellBox{
		geom.Pt(min(r.min.X, other.min.X), min(r.min.Y, other.min.Y)),
		geom.Pt(max(r.max.X, other.max.X), max(r.max.Y, other.max.Y)),
	}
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
