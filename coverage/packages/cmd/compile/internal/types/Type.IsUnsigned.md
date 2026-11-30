# Independent review of `cmd/compile/internal/types.Type.IsUnsigned`

**Verdict: FAITHFUL**

Evidence SHA-256: `3966c80813c20ea4068e08a4ce7c38e738b2c4b0401b22384bfc92290bf362a6`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `66abbb2ced82dced180d267f2aa206786bd6a5beee7ff1b7d9d114b74f76dd04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59bc1e62f55672020f966ed50d76e94c132f05470321ab8dfd5331a952ccb85a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `052487dc748cfdae1bdf6833d89bd31f9114e6eff8e1286fdcbbd806e04725b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01764a68c591a56af6979d7300cc6c470d30159c3d3fc9333e89b28e16f04ee1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da02a4e9c503ef79622cad9902385d45d7b59add5b0fa1dec6c5554e1c6508aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4bd73a46fbfe5324e08ae346f8f4e88a25b29e70061991d85dcddac85021804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b7340d7acd69a4634c5ad42529ca398d86a898fef6dd7646813f451ac9c06c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `210da1c3d3165cee892126c07e235ee1b04ea3ae5e01204eb847affe9a76f859`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad13556ea301971d821481718dee0e2573458cbb59033c3f863356687efeaa33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a324ce3fbe1a36fa73f84a00ad7f7b3cffbab8da20ee309baa7ac7e9527490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20ee41321a8e04943144d3c443ac9dae9321290e34495fe3ab8e0751d839c919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8e10431551e472b170f756507eacc4e6349b87011ae7cd032be219525aede9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f742066e5e5eec53d8dafc02d32805ec787b9096e40b9444674fa036f0179a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac2fa88581e1c8c0487231ea2dee658e0424b66885e618f36e023462a0523586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e440be302fa31320660b145b11c0aabe831b6b490022ab5cfbc74e7b7360bf2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e92c735d267c250d7a5b4b8d61fb4f22cba38ffc3e4534b9ae6cd9aa7a60453`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea8c83624f282aba4f3edea1456d72002801fcfadebe07fcfc384e1127270eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `130ea5296e20459c75ed6aaa7ea545361a453a57ca9fcd17e52d4bd809e8b861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac22521c478e1acb3d8437843c60a6154af889438465a759aef2c6b73a56900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a3be954382e26dd8a7e757353442e47bbe6b59d8eca9536a8c4aac1d6d37f38`.

The unsigned categories include both uint and uintptr, and exclude signed integers and untyped rune.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
