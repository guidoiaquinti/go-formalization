# Independent review of `go/doc.sortedKeys`

**Verdict: FAITHFUL**

Evidence SHA-256: `2c23d082dd3f6ab439433a0250a58ad44617eda58b015e73e4219f08955813e0`

Returns a nonnil slice holding each map key exactly once in ascending byte-lexicographic order, independent of map traversal order and values. Nil and empty maps both yield a nonnil empty slice.

The Lean theorems prove byte-lexicographic order, permutation and order independence. The native control covered raw byte ordering, nil maps, capacity and result independence. Reversing the sorted keys failed the control.

Pinned same-package Go on darwin/arm64 and compiled Lean compared with an independent bytewise insertion oracle. Eight fixed cases and 60,000 generated cases with PCG seeds 17, 2718 and 65537, stream 0, including prefixes, arbitrary bytes, overwrites, varying values, and nil and empty maps.

Projects a map to nil or a complete duplicate-free enumeration of raw string keys. The model uses a lexicographic sort abstraction and excludes the internals of Go's delegated slices.Sort and slice allocation details beyond nilness.

[Model](../../../../lean/GoLean/Go/Doc/SortedKeys.lean) · [Comparison](../../../../difftest/go/doc/sorted-keys/check.go) · [Reviewer control](../../../../difftest/go/doc/sorted-ident-review/main.go)
