# Independent review of `go/types.substMap.lookup`

**Verdict: FAITHFUL**

Evidence SHA-256: `5d1ca552c8095faa2ec988bc253513005fa0d0726588e506b959d9c5c2668976`

Reviewed pinned Go 1.27.0 `src/go/types/subst.go:44–49`. Returns a stored nonnil Type interface, including a typed-nil Pointer or TypeParam. An explicitly nil argument or omitted entry falls back to the queried pointer, including a nil query represented as a typed-nil interface.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/subst-map` matched all 729 rows. The independent control passed ten literal native and Lean cases and rejected ten alternatives. Supplemental native checks observed explicit nil and typed-nil raw map entries. [Independent control](../../../../difftest/go/types/subst-map/review/main.go)
