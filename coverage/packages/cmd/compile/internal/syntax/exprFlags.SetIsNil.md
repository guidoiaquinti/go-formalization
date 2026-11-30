# Independent review of `cmd/compile/internal/syntax.exprFlags.SetIsNil`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The setter uses an inclusive bit set, preserving the other 15 bits. The native control also applies it twice to confirm idempotence. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `de7247e2b5c3f658596b37c4fb9f712c5b6cae8da84b7bc7904215ef71384dce`

## Independent review, 2026-11-28

The pinned pointer setter ORs bit 4 into the stored uint16, preserves all other bits, and is idempotent. Selecting the adjacent bit failed eleven fixtures and overwriting other bits failed ten. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `de1f170d1171952a87da3e99836254c1ce2489ea10e1f7dd978ded36476861c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e36555d3445d5dd84e128192e23a8afa27e313e11f819250e3caadd2017cb15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7df12478a7bfcbf1d7c53860ca58e1820e4b9a0422a65dd7846bb24f56ccd87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec902f8213eb3dddf6d0426b98bde08c1cba645e2337479c120e0f1e303ab7bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b883434b36b978475256677b578f4e9dcb4b6e591707ee125b6330456d6c4916`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
