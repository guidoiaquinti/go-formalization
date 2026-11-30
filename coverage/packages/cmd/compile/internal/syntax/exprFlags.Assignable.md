# Independent review of `cmd/compile/internal/syntax.exprFlags.Assignable`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The getter observes only its designated bit, including in mixed words with untouched higher bits. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `4e67e1393f6551ef8beec0e21f6f30a5ec6546039ef42715cab9c4691e41e2ad`

## Independent review, 2026-11-28

The pinned value getter returns whether bit 6 is set. Reading the adjacent bit instead failed two one-hot fixtures. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `fc7cf686307c4ceadfd7a1c76db7c721ad1e5c53c89fd1e36cf26378cd95ed88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1210685b747a4c22bfe44eb5f40f2afe7f8956f16e30f7b4ad6015b27b04b2c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3086d6a2faed1523c3a9db2daa8e5631441bbe71da9d4165aa9d3397673e2bef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f50eb40103adc51f26ce42a3b63cb9ae14bb9964df9157dc4edd4312e49d00f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ca118f88aa79bfd4ac815243e0159f189b8c89bc8fa2cb2424f1a66e2cb9b09`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
