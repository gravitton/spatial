<div align="center" width="100%">

<a href="https://github.com/gravitton">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/logo-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/logo-light.svg">
  <img alt="Gravitton spatial" src="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/logo-light.svg" width="300">
</picture>
</a>

[![Latest Stable Version][ico-release]][link-release]
[![Build Status][ico-workflow]][link-workflow]
[![Coverage Status][ico-coverage]][link-coverage]
[![Go Dev Reference][ico-go-dev-reference]][link-go-dev-reference]
[![Go Version][ico-go-version]][link-go]
[![Software License][ico-license]][link-licence]

Generic broad-phase spatial indexes: spatial hashes, flat or wrapped, with box, point and cast queries and touching pairs

<hr>

</div>

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/hero-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/hero-light.svg">
  <img alt="The map over the cells of a spatial hash: the keys QueryBox returns for the scout's view of radius 6, the keys QuerySegment returns for the line to the goal, and the pairs of keys that touch" src="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/hero-light.svg">
</picture>
<br>
<sub>Every picture in this README is drawn from what the package returns for the call beside it.</sub>
</p>

## Features

- **Generic** – any comparable key, any [`geometry`][link-geometry] number type for coordinates.
- **Broad phase only** – an index answers which keys may touch a region; the shapes decide.
- **Spatial hash** – `Hash`, a uniform grid of cells over an unbounded plane.
- **Wrapped world** – `WrappedHash`, the same cells over a world whose opposite edges meet.

The rules behind them are in the [package documentation][link-go-dev-reference].

## Installation

```shell
go get github.com/gravitton/spatial
```

```go
import "github.com/gravitton/spatial"
```

## Usage

An index holds a key and a box per entity, and answers which keys may touch a region. The shapes
decide the rest.

```go
index := spatial.NewHash[Entity](64.0) // cells about the size of a typical entity

index.Set(player, shapes[player].Bounds()) // insert, or move after the entity moved
index.Delete(bullet)
```

### Collisions

```go
var pairs []spatial.Pair[Entity] // reused every frame, so the broad phase allocates nothing

pairs = index.AppendPairs(pairs[:0])
for _, pair := range pairs {
	if contact, ok := geom.Collide(shapes[pair.A], shapes[pair.B]); ok {
		resolve(pair.A, pair.B, contact)
	}
}
```

### Queries

The figures below store these boxes, one key each in the order given, in cells of 32:

```go
index := spatial.NewHash[int](32.0)

for key, box := range []geom.Box[float64]{
	geom.BoxFromMin(geom.Pt(6.0, 8.0), geom.Sz(20.0, 16.0)),
	geom.BoxFromMin(geom.Pt(38.0, 10.0), geom.Sz(24.0, 12.0)),
	geom.BoxFromMin(geom.Pt(52.0, 30.0), geom.Sz(14.0, 30.0)),
	geom.BoxFromMin(geom.Pt(76.0, 6.0), geom.Sz(28.0, 18.0)),
	geom.BoxFromMin(geom.Pt(114.0, 14.0), geom.Sz(12.0, 12.0)),
	geom.BoxFromMin(geom.Pt(140.0, 8.0), geom.Sz(30.0, 22.0)),
	geom.BoxFromMin(geom.Pt(8.0, 44.0), geom.Sz(16.0, 24.0)),
	geom.BoxFromMin(geom.Pt(30.0, 70.0), geom.Sz(26.0, 18.0)),
	geom.BoxFromMin(geom.Pt(80.0, 48.0), geom.Sz(32.0, 24.0)),
	geom.BoxFromMin(geom.Pt(98.0, 76.0), geom.Sz(12.0, 14.0)),
	geom.BoxFromMin(geom.Pt(130.0, 50.0), geom.Sz(22.0, 28.0)),
	geom.BoxFromMin(geom.Pt(162.0, 56.0), geom.Sz(22.0, 16.0)),
	geom.BoxFromMin(geom.Pt(150.0, 76.0), geom.Sz(10.0, 12.0)),
	geom.BoxFromMin(geom.Pt(176.0, 8.0), geom.Sz(10.0, 20.0)),
} {
	index.Set(key, box)
}
```

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/queries-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/queries-light.svg">
  <img alt="Fourteen boxes over the cells of a hash: the cells a camera box touches, shaded, the four boxes QueryBox returns, and the cells around a cursor, shaded, with the one box QueryPoint returns" src="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/queries-light.svg">
</picture>
</p>

```go
camera := geom.BoxFromMin(geom.Pt(44.0, 18.0), geom.Sz(68.0, 50.0))
cursor := geom.Pt(92.0, 60.0)

var keys []int

keys = index.AppendQueryBox(keys[:0], camera)   // what to draw
keys = index.AppendQueryPoint(keys[:0], cursor) // what is under the cursor
```

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/casts-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/casts-light.svg">
  <img alt="The same boxes twice: a segment from a guard to a target, with the cells it walks shaded and the three boxes QuerySegment yields numbered in the order it yields them; and a ray from a turret out of the yard, with the cells it walks shaded and the four boxes QueryRay yields numbered the same way" src="https://raw.githubusercontent.com/gravitton/spatial/refs/heads/main/docs/images/casts-light.svg">
</picture>
</p>

```go
guard, target := geom.Pt(4.0, 90.0), geom.Pt(188.0, 40.0)

sight := geom.Seg(guard, target)
for key := range index.QuerySegment(sight) { // line of sight, stopping at the first wall
	if geom.Intersects(shapes[key], sight) {
		break
	}
}

turret, aim := geom.Pt(186.0, 90.0), geom.Vec(-3.0, -1.0)
keys = index.AppendQueryRay(keys[:0], geom.Ry(turret, aim)) // what a shot may hit, in no order to rely on
```

### Wrapped worlds

A world whose opposite edges meet pairs a box past one edge with what lies beyond the edge across
from it:

```go
world := geom.BoxFromSize(geom.Sz(1600.0, 900.0))
index := spatial.NewWrappedHash[Entity](64.0, world)

index.Set(ship, shapes[ship].Bounds())          // the box anywhere, wrapped into the world
pairs = index.AppendPairs(pairs[:0])           // the ship at the right edge with a rock at the left one
keys = index.AppendQueryBox(keys[:0], blast)   // what a blast reaches, across the edges too
for key := range index.QuerySegment(sight) {   // a line of sight going on from the opposite edge
	// ...
}
```

Full reference: [pkg.go.dev][link-go-dev-reference].

## Resources

- [A spatial hash for broad-phase collision in Go][link-post-spatial-hash]

## Credits

- [Tomáš Novotný](https://github.com/tomas-novotny)
- [All Contributors][link-contributors]

## License

The MIT License (MIT). Please see [License File][link-licence] for more information.


[ico-license]:              https://img.shields.io/github/license/gravitton/spatial.svg?style=flat-square&color=lightgrey
[ico-workflow]:             https://img.shields.io/github/actions/workflow/status/gravitton/spatial/main.yml?branch=main&style=flat-square
[ico-release]:              https://img.shields.io/github/v/release/gravitton/spatial?style=flat-square&color=e8883a
[ico-go-version]:           https://img.shields.io/github/go-mod/go-version/gravitton/spatial?style=flat-square&color=007d9c
[ico-go-dev-reference]:     https://img.shields.io/badge/go.dev-reference-007d9c?style=flat-square
[ico-coverage]:             https://img.shields.io/coverallsCoverage/github/gravitton/spatial?style=flat-square

[link-release]:             https://github.com/gravitton/spatial/releases
[link-go]:                  https://go.dev/doc/devel/release
[link-contributors]:        https://github.com/gravitton/spatial/contributors
[link-licence]:             ./LICENSE.md
[link-workflow]:            https://github.com/gravitton/spatial/actions
[link-go-dev-reference]:    https://pkg.go.dev/github.com/gravitton/spatial
[link-coverage]:            https://coveralls.io/github/gravitton/spatial
[link-post-spatial-hash]:   https://gravitton.github.io/blog/posts/spatial-hash/
[link-geometry]:            https://github.com/gravitton/geometry
