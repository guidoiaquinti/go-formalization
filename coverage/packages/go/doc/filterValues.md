# Independent review of `go/doc.filterValues`

**Verdict: FAITHFUL**

Evidence SHA-256: `c756c77992644c187f6d7b83ef74a5b6d5ea115da5c7a82b4593bcf5986c8911`

Stably compacts values whose declarations match, preserving nilness, capacity and backing storage. Visits declaration names in order until the first acceptance or panic and keeps the backing writes completed before a panic.

The independent native control checked three cases for aliasing, exact callback order and short-circuiting, nil versus allocated empty input, and prior writes retained after a panic. A pinned-Go source mutation returning a fresh copy failed the alias assertion.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared against an independent visit and stable compaction expectation. Twelve fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers repeated pointers, nil entries, short-circuiting, binary names and spare backing.

Projects AST declarations to matchDecl's ordered stream of visited names or invalid dereferences. The native driver supplies actual value and type specs, including named fields and methods, and checks extraction, short-circuiting, and aliasing. Lean proves scan and backing contents against the projected stream. Callbacks may return per-visit answers or panic and may observe the backing, but may not mutate the slice or AST. Panic payloads are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/FilterValues.lean) · [Comparison](../../../../difftest/go/doc/filter-values/check.go) · [Reviewer control](../../../../difftest/go/doc/filter-values/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=filterValues
```
