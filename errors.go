package spatial

import (
	"errors"
)

var (
	// ErrInvalidCellSize is wrapped by the panic value of a cell size that is not positive and
	// finite.
	ErrInvalidCellSize = errors.New("spatial: invalid cell size")
	// ErrInvalidWorld is wrapped by the panic value of a world without a positive and finite extent
	// on each axis.
	ErrInvalidWorld = errors.New("spatial: invalid world")
)
