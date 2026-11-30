# Independent review of `go/types.TypeParam.Underlying`

**Verdict: FAITHFUL**

Evidence SHA-256: `caf925115893ba13eb539822618736366617883942eb67563607294765104263`

The method returns the interface produced by the bound helper. The fixtures distinguish a named interface’s underlying interface, the invalid/type-parameter fallback, and nil-bound panic.

I independently replayed the exhaustive pool of 1,470 constructed rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Six fixed Go and Lean fixtures distinguished ten altered observations.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/typeparam-state/review/main.go`.
