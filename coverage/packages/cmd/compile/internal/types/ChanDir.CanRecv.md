# Independent review of `cmd/compile/internal/types.ChanDir.CanRecv`

**Verdict: FAITHFUL**

Evidence SHA-256: `2cbd8e18e7b6b8658e8d8a51b42fda99c9ddf900313ad9a415796eec4e4d3dab`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `d94a8dbe5dff5ed080b4460d1e82b0d3bc55de24482392b6a8faab70e93b1cea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bad61a5a43657e9eddee491efaca5715338c02849eeba552e09f87030ddf48c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dae0e29b3e9730a3805821d8fd06f194de7abbf321b320456000027b952b82a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd8bfbb9a3b905084017324cd56d9723dd368220c64c2a90a448d1480bc93e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `741546dd484fac5ec25dcf507b17bf20014627312e4de35b9cc1335eb02e8d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474d953cf9a5f86bddb4900250e9fd1275c310e4e21690e93a9d11c9ab121f91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3a906a8b6fdeddbeea14be5ac7b318fdd56e7bbdf036a82b7322e420beaab37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08b0248de078ed92eae66db727e3661e66b9722387a682527816964db344232f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b04ae7b4b6058dea1b4d6f4e394a22323e1aaaca9373343d27b8d8ad2a5070ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ccd8436469f4cf65f58ee0c0a83fae1eb925f1cc0edc90f89d7dd25a00b1afb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ff81d82bf0c1d495d564759b8d36fd8ebafe2665960f7f0c428235f6c2ebb4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b141f4f81b6039615f10d29319c66a0396c248623aeea1b0b6a08542494d0acb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd3e1ef1b52a1380d2d87169d367de43fd94f884f86c4debb3e233fb910b78ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ce5e796238489cbdecfe3fa7fc1cb7862e683070e70bc05cf390d71196165d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61e8531f08d49fbf2dabf2d09d31030bc87ca3037d5aa8a68a52c6bc1904448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f9e8c3a56f15a6b4ce1188b38a09817d7a355667b4a059d519811abea119a8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b91d6598e1588f037a973b3b28a2e8f0e0c2f75dcc8e315d2db2a5a69515a01e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3f2ba4f05a5283f2f2c5761696c1fa9e91feda5b43db104f194cf0f49e3c00e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d5e1acce4ad4f030b0a0bf30517b34256d96093bae1423cfc166ef3f057aaf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2980c99e8266d8643e8c2e80ccaad090cdd3af2be558615d227cdd0f4c4c6e41`.

Receive-only and both-flags states qualify, while send-only and neither do not.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
