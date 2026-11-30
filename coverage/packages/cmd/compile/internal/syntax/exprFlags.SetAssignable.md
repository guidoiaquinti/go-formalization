# Independent review of `cmd/compile/internal/syntax.exprFlags.SetAssignable`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The setter uses an inclusive bit set, preserving the other 15 bits. The native control also applies it twice to confirm idempotence. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `3a0e24c9efb546b911e52475b4d5cc58d4771679bfc70f6d8b9babdb22ee0318`

## Independent review, 2026-11-28

The pinned pointer setter ORs bit 6 into the stored uint16, preserves all other bits, and is idempotent. Selecting the adjacent bit failed eleven fixtures and overwriting other bits failed ten. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `77568a74dd772eab5cae391ac55c95a4dc758a55e351f57def102b4ca2977fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d59df2a39b08d3e9790f72851d2ef4e557471b4a3e2a0b5f8fbd30370ca8e5e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7000d35d77a81a56884c244cdf3eee3609bff14506d0a590de47dc3dc8993bc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2705a3e3a05f726f31a6bc012c7244e439bdd02b74643907803af6e5172d28e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da93b605044924860f88f1d4ae4366b53d00bd0157bd24976176a9228006577b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
