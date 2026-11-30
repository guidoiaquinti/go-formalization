# Independent review of `cmd/compile/internal/syntax.exprFlags.SetIsVoid`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The setter uses an inclusive bit set, preserving the other 15 bits. The native control also applies it twice to confirm idempotence. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `8c984165ae91065ad5ba8f517e7584f54c0aa12218af767741795e4425f25f11`

## Independent review, 2026-11-28

The pinned pointer setter ORs bit 0 into the stored uint16, preserves all other bits, and is idempotent. Selecting the adjacent bit failed eleven fixtures and overwriting other bits failed ten. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `a16efa77a7242e6e5ee3140a31b303d7bc1f258bcbd45bd4e774cff479e71798`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86b09383a979f7cd5c102eddc6381c0d6e82c1d64764394431cd8b289688bb50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `804b6e9606d3527eb4c694d378f40cec0d6eeaa635ca90969049303588620896`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1efefa773e40e1ef26a6faa8388feb41aa9ff37efeee59e890c23ac016d6f31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `085863611d5fc924a31713957bd694cdd0459e9ad00b3ac9095eb8e682e5ba88`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
