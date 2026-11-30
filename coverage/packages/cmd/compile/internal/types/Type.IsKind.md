# Independent review of `cmd/compile/internal/types.Type.IsKind`

**Verdict: FAITHFUL**

Evidence SHA-256: `75e778b7dfee4422c7100db5d735545e3b67a090763558248b8a3739012e6440`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `ca2656e1dc8c7d6bad48a8a1de2c27316c008a44eb7dc0db9ee51d8be8f2315a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc0ca2ec180acd9dcf5c6f6b2673531d6ca045026f2823f95e4fa5897aba0c7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dab26fd73bb619582c24a881733b3b24c846804b80a1031513f21bc48ca6497`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d889b59856f4bc5773099c572a9c9eef1b259c86b23a7ce4553459c2a36d6014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c10bfe30f37aa9f3e8cd33650e31afdcae1481026b158d512036c4fe4f024e95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `404bf1e30f15b2c876e66ad91e9a0e51942cf81aec4173de81f0568f4e04214f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6a91e4412ca6b3483579d0deef0c93d368c64232d0b0219d0885354c9595b1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a8bc048fec0efc674eecc682eeea32f1842d6fcb4bdcb98f8b298026da351db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `912bf8b20c3732b669f9dba4cbab88d2c0292c5997347c738d89949539766f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e01acd7f5a743bbdfd7e07493536b535111786f9118c22020c117c45e9fccada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87f1ecb33478e2677997c0c0b15140b741ac2ccbaec751da915481e54f8d8dba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc6e083c21f773ea82e96d87d70a1d392ea670d724376026cc4f3aa1ef1663a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1981947922f080e81c98432852be5377ee336dd01e75394a748676b857b67043`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17b43b2af725902dd2a1eda53b4c65680aaef7e5f59144938f5a1d8eb204eeec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf944af15432f88d4aadc065623f494b83a6f903ea7cef67896816d0744b3673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcddde7b78abb3e9c64e438c9f9a798ccf03d9f444681b940b67a3c1070244aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `369997dc32669d7128b076d2719a2bc5efbbdf97b59a508b944e6438bee7ecb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61fffda5c287e2b332d8a667c180f2493456c990f8f3558aeafba69161f4e315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36b750b9454227c009d2c7c2654138164946ae9a16e70aa4133825f3e7b143ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44e3c7b5fcc5a27f7f221a80f1209f3e8a5e044c8a14df6cfeaf8fb038d94012`.

A nil receiver returns false. A nonnil comparison uses the requested byte and the stored kind, including requests outside the defined kind domain.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
