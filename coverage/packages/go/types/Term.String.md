# Independent review of `go/types.Term.String`

**Verdict: FAITHFUL**

Reviewed author commit `a8d07c9` against pinned Go 1.27.0. The controls distinguish the nil receiver ∅ from the nil type 𝓤, which omits the tilde even when present. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,100 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject fifteen incorrect observations across the ten declarations. The scope covers the registered term type identities and spellings, ordinary union receivers, and deterministic callback prefixes.

Run the [reviewer control](../../../../difftest/go/types/union-terms/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/union-terms/review`.
Evidence SHA-256: `45268659a5ebdb992fd0242fb15a63b1a00ba2e1ebbe6f0611e0d9eb247c1932`

The current Go 1.27.0 darwin/arm64 replay passed 62,100 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed and rejected fifteen altered outcomes. Native checks cover constructor backing, identity, iterator restart and the exact nil sentinels in term formatting.

Previous fingerprint `018079f37ce9d29e8242a028b849e4e527906a0aacd530eb60e2c7ed9eca346e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fddc193bc92265f37581596aeb6c99ca410dbf1a61810c7223a3ce8f87a2506a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0570202ae8064b0f89cb15624b2299753df22f5c069b297366aa145eb6d5cffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbd314bc2608d4b9e89ba1016a3fb72a94196f4d6f627e44069cfa7a3b027d8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64fdaf378829fccbf0ad1583716494776273c76675e656a9c34c63192ac15991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43040b6613b8f940ecaddf464a17fb9416aa66950306d32afa84338200cb9b0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae30a3a80a18ddd6f75c42ce8b7355e8b8912452336ac703bd29eb4feddf14f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `673496d5a62220a57a5859ad878838abc7af0a664d60d84d9a29ccb01502dacf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3221fa57ccbdcc1448621e0d98172ce0bb6ea4ec4c1ea94cea19d84410331596`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `293f2ceb5a7e354643d8b338488cc7daae6d8553bdc3fa8d7b87959c2f1b2bac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5a460cd1c191986b635e0f72ece3a7be25673cb0700233ced6e2244abf5f68d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a68c1d65cc244663e26a6b11730d019b9bbb224c4fda579b48eaa4c4be8eb3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `986f82387d69a10682c510e0baf723f9ea81ba1502236b820c804274f4509aea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8b6b18f4ed3a71ac243b93ff607cda7fd19010a74d8e5a3dfe6510561c2bdab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a936f67a9e9a4ad95d59c4d95b0ae02fdffdcaf7cc2a72698ea0d1b1c849dbd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `318b33dbfcf8acbc42e18d5e1ac4497021d9d94da1586f557e90d6480c7292a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e2dc2fa894de62a5c34b91b2bdcc6ee0e4d3f2b4c60b288b4070f0dd25cc0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d8edbc48b59b1f9107a715a3a9ed3fbcea8a297fbbd6ffc729e2fa4d5c58ce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `885d35635967c6c569dc56b7f73b375b9245867e5866eaeb8c3c77fe7ff3657e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1425ad2cebe14de72b6a34e7d196ef4597a275d2b50a792f73cb3f04096348e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3548b42a261764c4113492788d713e6efcfef36d7a67b86b6c648ab5cd967f37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55d839f4cc2f758eff008002ae6c737d126aaa5d6510c337f7940a7a7b658a56`.
