# Independent review of `cmd/compile/internal/ir.SelectorExpr.Sym`

**Verdict: FAITHFUL**

Reviewed author commit `9a54fb9` against pinned Go 1.27.0. The selector retains its own symbol while the selected field has a different or nil symbol. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the projection oracle agree on 65,536 exhaustive assignments of four symbol identities. Three independent literal fixtures reject ten incorrect observations across the batch. The separate native control exercises live shared metadata and exact pointer identities. Scope is ordinary initialized node metadata.

Run the [reviewer control](../../../../../../difftest/cmd/compile/ir-symbols/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/ir-symbols/review`.
Evidence SHA-256: `0be05c279b19bb7e7c8a12d5aa2fc4f9bf8736d261f96cf0147a744e2358b277`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2be9729077183c8630a102c28d99f4b4a8b9653172b2e0df7d9187aaf06486c4`.

I independently replayed all 65,536 symbol assignments in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `d570354fd3dcb371090eedd2de9bbe2929ae81dd0fc67d31b5aa6cebbcffe778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a7f866474930d28a627b3638acf027f04853efc005d220d779103ad664f76f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebd1daa7777b723696612cd46df32943ccd28cf7a6b315cb5950dc4a5b59f49b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03bbf6697540fa6f866bc56c1494474edffb327d7ed74a89592a2e195d04e896`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55197b02f7bb5f84ca5291eecc06f3ccb1a2d48d9c7566c4ff142afd900f62a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea067bec9237c194d66ec98c20639941bb9df29d2cf87a68dfe1bc274c867e84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `704378102dde40d1abc23165ecd040cf9a5fab6e473e3680c99fedd1177c9dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d8f95dcb93e023c96fa240f92549db118153ddd223a87b58313e7a90aefcda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d076a578da426c4a8e0838d93c699a353ddcf622915297d7931f11bc7f9d586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4899e545bc0b2b6406ce71faf780417715c84a25a72abee5da358b66abe7d3cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `723ba59206761629bf89aa4a52c0fe69ea80e0dba54ee93c5dae9fda6aeb9d77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af6ee110e7881d20d4cc3995cf84f7a4191928f8ab805f7152d987fb6c7741f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6aafde8ed4860c6b5899f108251f17e27106d5e03a973b2a9d240d4acbdb179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1520f2a2b541db65317357c08b4e3b6713fd333eb7b91e185f70be4fc2f536a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9190b2949afee41131a42a26a3b9d0a3c3ea01bc2ebf7bdbc352a2ae8eb4022`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b32ea08ffb4e95d5368b97fdcff0b511cb4032a87b80ef9125965c0520e85b08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9967a7800fdd45b27f977a895c3b36ee2906266ea8977cb5f1dd2b0c1fc23b25`.
