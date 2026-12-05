# Independent review of `internal/fmtsort.Sort`

**Verdict: FAITHFUL**

Evidence SHA-256: `224f3579a62f9d913eff71fc7f55dc0bdb48b292b2ec14c810302682bd9093ea`

Pinned Go sorts a snapshot of complete key/value pairs and returns nil for a valid non-map value. The Lean proofs show permutation of complete pairs and pairwise ordering for homogeneous snapshots in each modeled key profile. The native comparison covers 51,025 profiles using seeds 17, 103 and 2027.

The reviewer control checks a single NaN key with its exact payload and associated value, numeric keys on both sides of zero, and the nil-map versus non-map result. It rejects swapping values while retaining sorted keys. Distinct comparator ties, concurrent map changes, invalid values and machine-address ordering are outside scope.

[Model](../../../../lean/GoLean/Internal/FmtSort/Sort.lean) · [Comparison](../../../../difftest/internal/fmtsort/sort/check.go) · [Control](../../../../difftest/internal/fmtsort/sort/review/main.go)
