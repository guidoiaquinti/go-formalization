# Independent review of `go/types.TypeParam.iface`

**Verdict: FAITHFUL**

Evidence SHA-256: `0e6486fce28eb1dd05d6ae580199670ad842797781f36fa40ee91c0e9960cb69`

The helper distinguishes direct interfaces, fallback to the empty interface and creation of an implicit wrapper for a concrete bound. Native checks confirm the original embedded type and the presence of the initialized type set. Lean abstracts the type-set representation.

I independently replayed the exhaustive pool of 1,470 constructed rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Six fixed Go and Lean fixtures distinguished ten altered observations.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/typeparam-state/review/main.go`.
