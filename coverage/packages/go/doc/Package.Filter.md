# Independent review of `go/doc.Package.Filter`

**Verdict: FAITHFUL**

Evidence SHA-256: `548194733e31524316c5fc64c637ddda0b03ce05bc4d38886a55cec47615da9e`

Filters Consts, Vars, Types and Funcs in that order, then clears Doc. On panic, preserves completed slice assignments and backing writes, leaves the failing slice header and later fields unchanged, and returns no result. A nil package receiver panics before calling the filter.

The staged theorem preserves completed assignments and doc text when a filter panics. The independent native control checked success and a nil variable after earlier constants compaction. A source mutation clearing the comment before filtering failed the panic witness.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared against an independent staged-compaction oracle. Twelve fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers panics in each stage, direct and indirect type matches, nested member updates, spare capacity, and nil receiver or callback.

Composes the pinned filterValues, filterTypes and filterFuncs models. Slice and nested type state are projected by length, nilness and backing identities, with independent storage between package fields and type members. The native driver verifies capacity, alias-visible backing, callback trace, and selected unrelated package metadata. Callbacks do not mutate the AST or package, and panic payload is outside scope.

[Model](../../../../lean/GoLean/Go/Doc/PackageFilter.lean) · [Comparison](../../../../difftest/go/doc/package-filter/check.go) · [Reviewer control](../../../../difftest/go/doc/package-filter/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=Package.Filter
```
