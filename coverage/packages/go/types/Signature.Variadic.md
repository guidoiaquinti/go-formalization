# Independent review of `go/types.Signature.Variadic`

**Verdict: FAITHFUL**

Evidence SHA-256: `5e5cebb02fa0f9c9fe4b5d03c6ba625affb6ddea1a5f95d0c5583b293ce55058`

Reviewed pinned Go 1.27.0 `src/go/types/signature.go:152`. Reads the exact flag independently of the parameter tuple. A literal variadic fixture has every pointer field nil, and a nil receiver panics.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/signature-metadata` matched all 65 rows. The independent control passed nine literal native and Lean cases and rejected nine alternatives. [Independent control](../../../../difftest/go/types/signature-metadata/review/main.go)
