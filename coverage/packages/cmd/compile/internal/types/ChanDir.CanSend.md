# Independent review of `cmd/compile/internal/types.ChanDir.CanSend`

**Verdict: FAITHFUL**

Evidence SHA-256: `ab72263133a297f439b77161073c7616ad31fd33997c9bb1b17c2c1b82e6ccee`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `bbe86d615cb9b05cf0e2f9bbb2f7824b523efdd9b933f278b1b680f7c9a00f7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `971242dec85d4564f1d047eec050affe1507f061b6260c68e9afb9d95f5e6572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e6d9d4f637638b0904320ba75f40eabee1f15c82260aeb761e9fc79705871b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e2be8d7842e8d5e9ad2e2d6b8d87994b2ab15506556caced4337fd9546397fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fcb21c0082f5fa7c3fe0afbe8875898627f9d0f99926b88caa3a3fed2e5f4f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63a07b6c0dad35fff10e677234cc25a01aef2d8c36b300abff4f4210e4b9bcc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2d7d6a2ce1a522916a3b6245e4776023d79d61c9ee8e43af51b6bf3f24bce05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc1ba274e444e2ae971f36fa8ffba663c032f0a9c15e16a81cd10e1eb4a95a47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `815c62e17e68c38e973a6d3b84ad953c57339167858ace9ea9e9a7716fa1cbc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9432346a468529412b7dfde148029d77dacb4fc53826ab1be79f6790196bab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18c14a7b19c9d2f4552a39d465158b0ea6638867fb91d68068c0e7d9d05fbf8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc58ab727c373eaa60333a928ac4417ea64b4a84e771a3dc141ecd364c3fc4dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b37d097786ee53b9fbf80e33493353cf7968ac1d95272a1c8704f2c77e4d2b42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a26bee8ed405efb30073a998ceab9be5d3c20e29c7863852011624bc20f626f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee632c1e28f005c6a04d055e8a7d714c73b5c348226831dcf6aec600427d49e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13f15e7df0038ccdd564e6826c6a50eee1f6a8c94c0bafeb0789136b24bd4986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76d63803f2a8c33e34a15e996a4d37b6c043f56a24cd6de9739b727dafd2aebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9340a0ff6980ed939a43849c33b013897ced3292051a0fdeb065b52170817d26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb898894c4fe59c4435d0d5cfc1f6ff2f57f1b963032104a4d8b59df11dba081`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c267c212b4da8b7d2b851ed351241dfd0d2c1048a21f94b1d86f476d7270c1ad`.

Send-only and both-flags states qualify, while receive-only and neither do not.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
