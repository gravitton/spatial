// Package spatial holds broad-phase spatial indexes for games. An index stores a key with a
// geom.Box and answers which keys may touch a region: the broad phase. It never stores a shape and
// never decides a collision; the caller narrows the candidates with the shapes of
// github.com/gravitton/geometry.
//
// # Types
//
// [Hash] is a uniform spatial hash: an unbounded plane of square cells, for keys of about the
// same size. Pick a cell about the size of a typical key; a key much larger than a cell costs every
// query a test, and a cell much larger than the keys makes a query test many keys it does not
// touch. [WrappedHash] is the same cells over a world whose opposite edges meet, answering every
// query across its edges, a ray as far as one full wrap. [Pair] is two keys whose boxes touch.
//
// # Rules
//
// A key is a candidate exactly when geom says its box touches the region: Box.IntersectsBox for a
// box, Box.Contains for a point, Segment.IntersectsBox and Ray.IntersectsBox for a cast. The index
// never disagrees with the narrow phase on a touch, the tolerant one included.
//
// Every query reports a key at most once, and every pair once in either order. Results come in
// no particular order, but in the same one on every run for the same changes made to a hash.
//
// A hash indexes boxes its caller keeps, so it holds nothing a snapshot of a simulation needs.
// Clear leaves nothing of the changes made before it: a hash cleared and set from the same boxes
// gives the same results in the same order, so one rebuilt every tick replays from a restore as
// it is. One changed across ticks and set again after a restore may give its results in another
// order than on the run captured.
//
// A query never changes the index, so any number may run at once. A change must not run beside a
// query or another change, and a hash must not change while a query of it is ranged.
//
// A box with a NaN coordinate is kept by Get and All and found by no query, as geom has NaN touch
// nothing. A box reaching an infinity is found wherever geom says it touches. A [WrappedHash]
// keeps neither, as no such box can be wrapped: its key touches nothing until it is set again, and
// a query with such a coordinate finds nothing.
//
// # Panics
//
// A degenerate value gets an answer; an argument with no meaning gets a panic:
//
//   - [NewHash] for a cell size that is not positive and finite: no cell can be drawn at it, and
//     the panic value is an error that errors.Is matches to [ErrInvalidCellSize].
//   - [NewWrappedHash] for that cell size too, and for a world without a positive and finite
//     extent on each axis, which cannot wrap: the panic value is an error that errors.Is matches
//     to [ErrInvalidWorld].
package spatial
