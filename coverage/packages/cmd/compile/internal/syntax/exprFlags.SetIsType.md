# Independent review of `cmd/compile/internal/syntax.exprFlags.SetIsType`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The setter uses an inclusive bit set, preserving the other 15 bits. The native control also applies it twice to confirm idempotence. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `f09f0e9dc76bc516d23d6302e99a5990990abad5b5cc15efe3ffeda58843b128`

## Independent review, 2026-11-28

The pinned pointer setter ORs bit 1 into the stored uint16, preserves all other bits, and is idempotent. Selecting the adjacent bit failed eleven fixtures and overwriting other bits failed ten. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `2e796b7c32ba40b000a419cc76278ea9c663fdd028457feeef2857ca9309323f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6da2beebae67740f755a79c4f27f85ee377a7159bf49fc2ba85ddf15d15a8cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c002cb6497ed628db3dd81f5310213b9498dd46996891ec3a5151d1b551b6ea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8371b23ee90a194193db5b1c9f3e0c155b9f058e37f826921c05076cd1f6eebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8706e202e328ccce8374c01093b4b97002381e5cf831f6755f8726664a64c2dc`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
