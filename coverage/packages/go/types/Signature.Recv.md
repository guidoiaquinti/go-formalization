# Independent review of `go/types.Signature.Recv`

**Verdict: FAITHFUL**

Evidence SHA-256: `8ef4bb4dd907846e43d6a86b35069617cf9b757846906b6c506b65c0ee15da43`

Reviewed pinned Go 1.27.0 `src/go/types/signature.go:136`. Returns the stored receiver variable pointer, including nil. A literal case enables just the receiver and distinguishes its identity from tuple and type-parameter fields. A nil Signature panics.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/signature-metadata` matched all 65 rows. The independent control passed nine literal native and Lean cases and rejected nine alternatives. [Independent control](../../../../difftest/go/types/signature-metadata/review/main.go)
