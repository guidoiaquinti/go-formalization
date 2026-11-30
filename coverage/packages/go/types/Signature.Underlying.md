# Independent review of `go/types.Signature.Underlying`

**Verdict: FAITHFUL**

Evidence SHA-256: `507e0be0583b1d2cb43d0b8246367dc1052e2e3dfb8779e02c8fc04b7b7bc98d`

Reviewed pinned Go 1.27.0 `src/go/types/signature.go:154`. Returns the original Signature pointer as a Type. The native type assertion distinguishes a typed nil Signature pointer from a nil Type interface, and verifies exact original pointer identity when populated.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/signature-metadata` matched all 65 rows. The independent control passed nine literal native and Lean cases and rejected nine alternatives. [Independent control](../../../../difftest/go/types/signature-metadata/review/main.go)
