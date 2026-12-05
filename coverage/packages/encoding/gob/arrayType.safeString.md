# Independent review of `encoding/gob.arrayType.safeString`

**Verdict: FAITHFUL**

The pinned formatter reads the caller's seen map, returns the current descriptor name on a stored true flag, and otherwise marks the descriptor before descending. The model distinguishes absent keys from stored false. Its prefix and revisit laws cover any finite resolved array chain and characterize both the rendered text and every final map entry. The separate nil-map theorem covers the failed first mark. Nonarray leaf text is projected and leaf behavior with side effects remains outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L321-L326) · [Lean model](../../../lean/GoLean/Encoding/Gob/ArrayTypeString.lean)

On Darwin/arm64, the exact Go 1.27.0 and Lean 4.35.0 replay passed 246 deterministic profiles. The native fixture exhausts the three map states for four tracked keys across three descriptor shapes, repeats each call with the same map, and tests three nil-map calls. An independent control checks a nonadjacent revisit through two registered array descriptors, overwriting an initial false mark on the root while preserving unrelated false and true entries. The initial result and the result of a second call matched in Go and Lean. [Comparison](../../../difftest/encoding/gob/array-type-safe-string/check.go) · [Reviewer control](../../../difftest/encoding/gob/array-type-safe-string/review/main.go)

Treating any stored key as already seen failed the proof of traversal through a fresh prefix. Clearing unrelated false entries during a mark failed the pointwise equality for the updated map. [Lean model](../../../lean/GoLean/Encoding/Gob/ArrayTypeString.lean)

Evidence SHA-256: `f1e9d50c23df6a76bf2f2760d0c6e7db34a5a70666dc6471d4d9ba3246038755`
