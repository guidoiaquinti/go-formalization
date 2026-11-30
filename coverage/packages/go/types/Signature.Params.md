# Independent review of `go/types.Signature.Params`

**Verdict: FAITHFUL**

Evidence SHA-256: `488cecacd303d928a434fcbd3defd1e852ebdfa5bd3cc2fcad4debf361342543`

Reviewed pinned Go 1.27.0 `src/go/types/signature.go:146`. Returns the exact input tuple pointer, including nil. The parameters-only literal case distinguishes it from results and the nil receiver case panics.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/signature-metadata` matched all 65 rows. The independent control passed nine literal native and Lean cases and rejected nine alternatives. [Independent control](../../../../difftest/go/types/signature-metadata/review/main.go)
