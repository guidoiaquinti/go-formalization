# Independent review of `cmd/compile/internal/ir.Func.Sym`

**Verdict: FAITHFUL**

Reviewed author commit `9a54fb9` against pinned Go 1.27.0. The native fixture uses a shared Name, replaces its symbol with an equal-spelling object, clears it and restores it. The function observes all three updates. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the projection oracle agree on 65,536 exhaustive assignments of four symbol identities. Three independent literal fixtures reject ten incorrect observations across the batch. The separate native control exercises live shared metadata and exact pointer identities. Scope is ordinary initialized node metadata.

Run the [reviewer control](../../../../../../difftest/cmd/compile/ir-symbols/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/ir-symbols/review`.
Evidence SHA-256: `f16523c19a366ed8344defbaf3d63ce4f7bdd5c4874dab1ec5e281d26eab15f2`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `60670199bac891658798b3bbcff4450914ccedb7c99365fdfece80e7f42b9b2c`.

I independently replayed all 65,536 symbol assignments in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `03fd577ac3acdf2c93f75e01e5b06da10d9ed97c9f7babd9af4ad84e37bacca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4275b7c9173c6298e43171d6190af808f72e24f66f7cc388078b9a518b28c24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bd2e7960c2ad07b3257fb7975f6b329e04d35cad1b73d228479ff6688806e49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9abff9b5389999da3aa5633fed911f01ce04266b47367e79e651e5485c8815a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4c26d5826ac4a2c88a5b582a221a9f724c6687dbc1cf24a1ebab2bbdbc8f948`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c54a1755d9c034b71594cd3eba2d1a1c4c7ccb05112b62e97baa977ba415e756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b632bffe1eddc49c468c7d4a4efedf4ba9f8f7b98894dd7a890e03a633a24b81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cb7745cdff5c52e42976b7dfb6abdfd66eefe6b438f084dd5622a3ba0bb6ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44ef6d05e5642c996ed6e25cff4f361da627b07fa8657e5819f7b3d70b27cb7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4caf25299d24b34bea1f2a8baea522af56d397ada82c9e402fc36a6873cc58c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27237ec9d7dcb39d5c8e72dbc68bb99c425e70c7b7b4a99d6af9b039b4bce84c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cb8f3440cd92a1b03092862be77b4034960a229ae913c71e896ce01dfcc002c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fd269f83efaa8076f7f6bceb19c3585b7f3c2b9706437e2f5f4e9d557ca7481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2da8690700d146538b1c2a439e4675f88a4aa7b4924984c01d9daf3bbea4edfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f15b150b8a6d296ae115b49b0559bcf5720a3a99e03f8c7abe298f58bbf41d36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a7acf2b999e9f1210f927301aea9dc21e2046af38727c92b5f85b61151c52c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eb18939d0c279ba07b6079e290cae0bafa45c3735c46ba0cd4251022e9a20d9`.
