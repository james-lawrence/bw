# Changelog

All notable changes to [anacrolix/multiless](https://github.com/anacrolix/multiless) are documented in this file.

## [v0.5.0] - 2026-11-30

Generic comparisons as a method with Go 1.27, `Then` for three-way comparison results, and a fix
for `LazySameLess`. The type-specific methods are deprecated but still work.

Changes:

- Add `Computation.Compare`, a generic method that compares any ordered values, available when
  building with Go 1.27 or later. `Int`, `Int64`, `Uint32`, `Uint64`, `Uintptr`, `Float64` and the
  `EagerOrdered` function are deprecated in its favour (#5, #6, #7, `06e01cb`, `403441e`)
- Add `Computation.Then`, which takes a three-way comparison result such as from `cmp.Compare`,
  after Rust's `Ordering::then`. `Cmp` is deprecated in its favour (#7, `1fd283a`)
- Fix `LazySameLess` never deciding the computation, so a later comparison could override its
  result (#6, `e516f01`)
- go.mod now says `go 1.21` (#5)
