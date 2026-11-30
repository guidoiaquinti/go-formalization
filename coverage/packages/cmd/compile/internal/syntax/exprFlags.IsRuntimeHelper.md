# Independent review of `cmd/compile/internal/syntax.exprFlags.IsRuntimeHelper`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The getter observes only its designated bit, including in mixed words with untouched higher bits. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `6e3edf1c61a53c630964d366bea2bf5c02df86ec174f95b103b31e1285966f9c`

## Independent review, 2026-11-28

The pinned value getter returns whether bit 8 is set. Reading the adjacent bit instead failed two one-hot fixtures. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `ae8edfc673b24f8fd5abbfc69dd44cec0cd2aeea3dbd06d8416e0a9a65860ad8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b3b57e570b7e4d1b69dc58ff7d77ef167132e8c7a9ac006d95917fae527895b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0716bcc41740300c2e4ed662833a18c2da9adc51fefec1f2c348852a7ba027a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff63933367f23b652951fb50b71b13645b0cd5614a9ffc2d8a3945d0c6fff77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1853789fe8f639906aaa5436081e8d764af26bde8e13b1a2cd3257d06bbf6ed8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
