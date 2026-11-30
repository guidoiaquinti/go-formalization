# Independent review of `go/types.Signature.RecvTypeParams`

**Verdict: FAITHFUL**

Evidence SHA-256: `62bd84c6ed7ec26776ade98ad866fa4a03620a5caff755574fbda777693677d5`

Reviewed pinned Go 1.27.0 `src/go/types/signature.go:142`. Returns the receiver type parameter list pointer, including nil. The literal cases distinguish it from the function type parameter list and verify nil receiver panic.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/signature-metadata` matched all 65 rows. The independent control passed nine literal native and Lean cases and rejected nine alternatives. [Independent control](../../../../difftest/go/types/signature-metadata/review/main.go)
