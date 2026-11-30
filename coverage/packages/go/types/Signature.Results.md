# Independent review of `go/types.Signature.Results`

**Verdict: FAITHFUL**

Evidence SHA-256: `933f30f275476217c6d22305242270c5666eec1d95259a4bb4b34a863b90067c`

Reviewed pinned Go 1.27.0 `src/go/types/signature.go:149`. Returns the exact output tuple pointer, including nil. The results-only literal case distinguishes it from parameters and the nil receiver case panics.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/signature-metadata` matched all 65 rows. The independent control passed nine literal native and Lean cases and rejected nine alternatives. [Independent control](../../../../difftest/go/types/signature-metadata/review/main.go)
