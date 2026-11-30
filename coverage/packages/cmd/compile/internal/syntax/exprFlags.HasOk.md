# Independent review of `cmd/compile/internal/syntax.exprFlags.HasOk`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The getter observes only its designated bit, including in mixed words with untouched higher bits. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `823c5da3f3159c8afe23a3984a82561d9eaffbae477218f46532fd83ba6b4f34`

## Independent review, 2026-11-28

The pinned value getter returns whether bit 7 is set. Reading the adjacent bit instead failed two one-hot fixtures. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `03dcd86801362af31573044187d2e0a0531d2b119ff8790bd4624b3dc069824f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a89dd481d93cbb3bffaab775c97b2e30c22f6b986b698e9207e8aa88b43e2f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b4dbb6fe5803a09112abfb6e998b35a0eee32fd1d6c43ae8f7c4d49de88161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9bd0e48d034e7b556fa5ef487a153971eee600181ad2fe861dd4c7fc2025a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdd84f7e9752660f8012e7823c5f9d7f94eaa1e465e40723815d6b2fa6e5bc0a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
