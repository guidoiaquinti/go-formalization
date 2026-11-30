# Independent review of `cmd/compile/internal/ir.BranchStmt.Sym`

**Verdict: FAITHFUL**

Reviewed author commit `9a54fb9` against pinned Go 1.27.0. A nil branch label and a distinct label-statement symbol distinguish the source fields. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the projection oracle agree on 65,536 exhaustive assignments of four symbol identities. Three independent literal fixtures reject ten incorrect observations across the batch. The separate native control exercises live shared metadata and exact pointer identities. Scope is ordinary initialized node metadata.

Run the [reviewer control](../../../../../../difftest/cmd/compile/ir-symbols/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/ir-symbols/review`.
Evidence SHA-256: `497ef4375d9b66f87c798c5586ee9b75c2bd40f8769a99a2913fb927eaf54abd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c396864998b6fbbd7b54a53e3da21e033c3752085c71301aeb8e8a1645414042`.

I independently replayed all 65,536 symbol assignments in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `fa793dbc5f3365280a080fd8c863a15e1a6b8f8d6ec4b531c5fe45cc3263e06e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `216a1863cf2cb4d50f88c0cba2b37de7d3577b03379ece19eb72fb9e0af1797e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60b16f9b9f18d8aa19dffaf114bf7c0f67f7e8d4c42a65e7f0b725f4b10aaf9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd3cfa84edf5b1a5f7df4fd12bf219d0a9ea2055d5d543da55d7fa411c220955`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `512b53d9fcba800294cc6254ed1e6a7087bf9a4515c077c20f84186e38a41599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `311936b1534e7c2b45575b569c63a8d5cf036175e04caddb28d58d4b5116489c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4537a21ad153da725a7e8483f27ef40d7cc17ad0b45ef8cb65d55bfdcb0c3cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `043174714c4d4fb56a1759435d6e2173e33956e8a36d97471373f38f2674c74a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4ba331995a47560ad30475da82de0087fbd385eb89333b9f4b5679e4803bca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d0294f9fb63aa731f70fae83b30dd7ed1030d6c361e0456fcdc37850722ad55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774ff1bc696c4215fc4209d5b90150abc8a481c319c99f1a8e4ff3f7720e91b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce77842e5c20c193dd20d3b1462e07585e089c40044b5ad12420f7790ab55673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `948f897b5e2dd76c388816573566538fcb714715d99ada1af1f835a95f2f2c95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d6c4b03fe4bb9e44261eddc68d10e7aec7ce491944b5039e14ba3ead88aacde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b57faab79d675f225b4dadd38beb47c671f7bb1745ae1abd956614549aa40fc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3327c1796c30ad3f2514826635c849e1b167bec5ac341d28a900e0153e00b4dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1344f67c95594c894d20f51561269eced2e96bb3c9d3efe7de9826cd16fbe67`.
