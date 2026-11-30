# Independent review of `go/types.substMap.empty`

**Verdict: FAITHFUL**

Evidence SHA-256: `9069c002b8156aa2d596d9714206db6d5fb1a62576b910efff699b9f76684ebb`

Reviewed pinned Go 1.27.0 `src/go/types/subst.go:40–42`. Returns true for nil and allocated empty maps and false for a nonempty map, even when the only entry binds a nil Type interface.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/subst-map` matched all 729 rows. The independent control passed ten literal native and Lean cases and rejected ten alternatives. Supplemental native checks observed explicit nil and typed-nil raw map entries. [Independent control](../../../../difftest/go/types/subst-map/review/main.go)
