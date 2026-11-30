# Independent review of `cmd/compile/internal/syntax.exprFlags.IsValue`

**Verdict: FAITHFUL**

Reviewed author commit `4faa646` against pinned Go 1.27.0. The getter observes only its designated bit, including in mixed words with untouched higher bits. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree exhaustively on 65,536 16-bit words on darwin/arm64. Four independent literal words reject nine incorrect observations across the shared control and exercise zero, mixed, almost-full and full words. The scope is stored flags on initialized receivers. Compiler passes that consume the flags remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/expr-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/expr-flags/review`.
Evidence SHA-256: `8e3fe9578a2596f78e62b09fe1ab2d7f490d249a450010e28167b0fcd01f61d6`

## Independent review, 2026-11-28

The pinned value getter returns whether bit 3 is set. Reading the adjacent bit instead failed two one-hot fixtures. The exhaustive native and Lean comparison covers 65,536 flag words, and the reviewer runs twelve isolated single-bit and endpoint fixtures and four mixed-literal fixtures on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `c302a9a28c6e8f20f65717fd03cf84dac88acc8459150002d9e9de08ede2e732`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e8af865ef17e651254a2508ea7acadb13ccccbc397c544746133b641f876acf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eb1a083f1b2e88a7bdfa6b5b09a19d6d892b7bf04da0022a41cb17d2d8e6682`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe00f4c77fa508cc7c61b772b86d087ff53c253feac8e3883dce6c398586aba5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85038f8c7269b16f265ced637300061d100f9e4141850c0651f2a9ce5f9471f0`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
