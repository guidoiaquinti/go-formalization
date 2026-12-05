# Independent review of `go/doc.filterCompositeLit`

**Verdict: FAITHFUL**

Evidence SHA-256: `9c38f0e8fe683d472ae2cc91b6a16c12e2e74004fec83c291633337fe9e70025`

Delegates element filtering, installs the resulting slice header only on success, and sets Incomplete iff it was already set or the successful filter shortened the slice. On panic, retains the original header and flag while preserving completed backing writes and callback order. Nil literals panic before invoking the filter.

The independent native control checked a nested reduction that leaves the outer length unchanged, in-place outer compaction, and preservation of a previously set Incomplete flag. A source mutation marking equal-length output incomplete failed the nested witness.

Same-package Go 1.27.0 darwin/arm64 versus independent stable filtering, backing, and callback oracle and compiled Lean. Fifteen fixed and 60,000 randomized cases at PCG seeds 17, 2718 and 65537, stream 0. Covers nil literal/filter/backing, typed nil expressions, nested filtering, both export modes, spare capacity, previously incomplete literals, shrink and panic-time partial writes.

Source-shaped composition of filterExprList. Native fixture checks nested composites with distinct backing arrays. Callbacks return or panic without externally mutating the element cells. The model projects expression identities, slice backing and nested effects through the delegate. Panic payload, allocation failure and malformed cyclic ASTs are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/FilterCompositeLit.lean) · [Comparison](../../../../difftest/go/doc/filter-composite-lit/check.go) · [Reviewer control](../../../../difftest/go/doc/filter-composite-lit/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=filterCompositeLit
```
