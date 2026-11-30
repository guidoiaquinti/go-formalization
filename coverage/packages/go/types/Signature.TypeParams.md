# Independent review of `go/types.Signature.TypeParams`

**Verdict: FAITHFUL**

Evidence SHA-256: `49789b5d6d226d52d29f0be82b9a1403a5ae3614da40d7a49624bb8ca08539cd`

Reviewed pinned Go 1.27.0 `src/go/types/signature.go:139`. Returns the type parameter list pointer, including nil. The literal cases distinguish it from a receiver type parameter list with independently assigned identity, and check nil receiver panic.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/signature-metadata` matched all 65 rows. The independent control passed nine literal native and Lean cases and rejected nine alternatives. [Independent control](../../../../difftest/go/types/signature-metadata/review/main.go)
