# Independent review of `go/types.makeRenameMap`

**Verdict: FAITHFUL**

Evidence SHA-256: `af1dab45524f705ddd75110bfea033170f3a94da1048430d53fa0e0ea831a755`

Reviewed pinned Go 1.27.0 `src/go/types/subst.go:31–38`. Checks equal lengths and stores the TypeParam pointer as a Type interface, preserving typed-nil targets and nil keys. The literal rows check last-write replacement and reject a mismatched length.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/subst-map` matched all 729 rows. The independent control passed ten literal native and Lean cases and rejected ten alternatives. Supplemental native checks observed explicit nil and typed-nil raw map entries. [Independent control](../../../../difftest/go/types/subst-map/review/main.go)
