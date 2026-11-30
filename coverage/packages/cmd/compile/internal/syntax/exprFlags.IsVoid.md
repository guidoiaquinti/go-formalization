# Independent review of `cmd/compile/internal/syntax.exprFlags.IsVoid`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The getter observes only its designated bit, including in mixed words with untouched higher bits. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `12d900fec2c1c5d668140fd82d355335dd824b839f56a5ecc6d9140f3ae0b6ca`

## Independent review, 2026-11-28

The pinned value getter returns whether bit 0 is set. Reading the adjacent bit instead failed two one-hot fixtures. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `701f7d7919ccbdb789d02c01174967e865eb5384936c68931691493d33a1a765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7271cb0edd2d245728a90fc99a03df78362109f5f11c399e5e6957d2e943267a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95d4ac2973572d2bb9bbf54eff28c2b63213ff0ef9cc495f2a32a6fef9fbe748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7f9c8f05b4d7aad8c0a7c4cecce955fdcff0be3978d605767373c9b046873f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6b271038e06fb328b5d56a2d51f4b2788768c776fad45e96a6ed8c46680e8d6`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
