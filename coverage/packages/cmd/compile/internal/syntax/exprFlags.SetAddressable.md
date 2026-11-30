# Independent review of `cmd/compile/internal/syntax.exprFlags.SetAddressable`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The setter uses an inclusive bit set, preserving the other 15 bits. The native control also applies it twice to confirm idempotence. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `08abdb023f544a943b975a4df390a2944cc4e447263cb677e763cc16d4b9ab9b`

## Independent review, 2026-11-28

The pinned pointer setter ORs bit 5 into the stored uint16, preserves all other bits, and is idempotent. Selecting the adjacent bit failed eleven fixtures and overwriting other bits failed ten. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `873b1f1443ee0bb09f10dce87d75e0f9089daf34546f3cb8068d2a4124b941f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aeaf0554c6c400ac788f0a4e801c3a5af47b2e4cd91864255d90c3d19626d34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c99572eccb02bafc7d28a0b122c34fe5a21b18fbaa87136021f597a48dce680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95bc602fb0e046f96a70f9e0fc8909ba217ec2a44e59ee6525f17c530be1b8d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33adc6f7535c25d23be150b597abccfcb1a2f023b026a0c9171f24ac9bca296f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
