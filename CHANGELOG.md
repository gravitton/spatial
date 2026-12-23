# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project follows [Semantic Versioning](http://semver.org/spec/v2.0.0.html) with one deliberate exception:

**a breaking change may ship in a minor release.** Breaking changes are avoided where the cost is reasonable, but a
Go major version changes the import path for every user, and for a package with a small user base that is often the
more expensive of the two. A breaking change opens its entry with **breaking**, and a release summarized by theme
opens with a **Breaking** group. Renames land as a rename; no deprecated alias is kept.


## [Unreleased](https://github.com/gravitton/spatial/compare/v0.2.0...main)

### Changed
- Require `geometry` v1.27.0

## [v0.2.0](https://github.com/gravitton/spatial/compare/v0.1.3...v0.2.0) (2026-12-02)

### Added
- `WrappedHash`, a hash over a world whose opposite edges meet, with the methods of `Hash`, its queries and pairs reaching across the edges, each key and pair once, and a ray cast as far as one full wrap

### Changed
- **breaking** `Hash.Set` stores the box with its corners in order, so `Get` returns it so and a box given with Min past Max touches what its corners span, where it was kept as given and touched only what spans it backwards
- Require `geometry` v1.24.0

## [v0.1.3](https://github.com/gravitton/spatial/compare/v0.1.2...v0.1.3) (2026-11-27)

### Changed
- Require `geometry` v1.22.0
- Every query and `Pairs` give the same results in the same order on every run for the same changes, where `Pairs` and a box query over many cells followed the order of a map
- `Clear` keeps the lists of its cells, so filling the same cells again allocates nothing

## [v0.1.2](https://github.com/gravitton/spatial/compare/v0.1.1...v0.1.2) (2026-11-22)

### Changed
- Require `geometry` v1.20.1
- Require `assert` v1.9.0 for the tests

## [v0.1.1](https://github.com/gravitton/spatial/compare/v0.1.0...v0.1.1) (2026-11-18)

### Changed
- Require `geometry` v1.20.0

## [v0.1.0](https://github.com/gravitton/spatial/commits/v0.1.0) (2026-11-06)

### Added
- `Hash`, a uniform spatial hash over an unbounded plane on `geometry` v1.18.0: `NewHash`, `CellSize`, `Set`, `Get`, `Delete`, `Len`, `Clear` and `All`, with `ErrInvalidCellSize` wrapped by the panic of `NewHash`
- `Hash.QueryBox` and `Hash.QueryPoint`, with their `Append` forms
- `Hash.QuerySegment` and `Hash.QueryRay` as `iter.Seq` that can stop early, with their `Append` forms
- `Hash.Pairs` and `Hash.AppendPairs`, every pair of touching keys once, and the `Pair` they return


