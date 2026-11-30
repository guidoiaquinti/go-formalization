# Independent review of `go/types.makeSubstMap`

**Verdict: FAITHFUL**

Evidence SHA-256: `e8a8c480e5d8ce9cae48f5dd4400642e66c265060bbd7d319d64faee3d4f9bc0`

Reviewed pinned Go 1.27.0 `src/go/types/subst.go:20–27`. Asserts equal lengths, keys bindings by exact TypeParam pointer and writes in list order. The independent controls distinguish same-named parameters and verify that a later explicitly nil argument replaces an earlier nonnil argument while the map entry stays present.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/subst-map` matched all 729 rows. The independent control passed ten literal native and Lean cases and rejected ten alternatives. Supplemental native checks observed explicit nil and typed-nil raw map entries. [Independent control](../../../../difftest/go/types/subst-map/review/main.go)
