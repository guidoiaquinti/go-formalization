# Independent review of `cmd/compile/internal/syntax.exprFlags.IsNil`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The getter observes only its designated bit, including in mixed words with untouched higher bits. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `a2b2b9b1c728d9cc8b844234eb6839c39aadcd0fb80ae84c4e1c479e76932728`

## Independent review, 2026-11-28

The pinned value getter returns whether bit 4 is set. Reading the adjacent bit instead failed two one-hot fixtures. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `d748b39cad05c069c081ee8e75d2541e28ff61a22dd921f6f2c143785c282c0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5967643aa870f6e9372f2b173b12c145606f5d9f9426115fa80eb2dcbd2372`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb7f01c8653126250af7b4d62217cdea8961648f4c1a35210bd1b527325467db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a1c6fa03bbaf557e176bfaa3159330e064ff286f66846a46624e10e45277fa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `606b49864468cae59f602f9a06a8441baa6a0eadb064096894ab481f9925c5dd`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
