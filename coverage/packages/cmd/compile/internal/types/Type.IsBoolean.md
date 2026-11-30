# Independent review of `cmd/compile/internal/types.Type.IsBoolean`

**Verdict: FAITHFUL**

Evidence SHA-256: `be1cf18db694e0d4428b6e7cded10f9921aaf0896561e67e7093bd1243815762`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `dd82143e6b01e2fd1df0bff6d820014167ac9b41aa7c8c715576a830bd758033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fc406f98c077ab2cd17ef94ecf6db1a3acfdab3507e05384fc11fef719512ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ddc7a55e36c73cb730734d3f336550e44202f31d4ccb7be7c220942a2fffd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f325384d17b4066f23e44568cc5ce5db9370e6856444a0ad5e8bf3273b8ee19e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14145c9bc56b635afde14e59b46410962e6ca23668ba2da98de4b23c2bac514d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b8d7930f675ed4d68bcbc3b15dc28242764d0397634c444b9a29ed6746b3518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b17e65b7b6c2ff7b01d8cc21d29412d60bd10f94760e2e0536140d0e695ded7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bcdd26b795de563dda9507d9ee2ffe111be1c36c2071ec75ecb8fc04f642cb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa7b3287aeb2d5767d99215f667f242da46f24daa03f11659fabe36ba224da5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7cd51f5cd2f3af6be2c51289fcaebfb2785b737580d3d43d5f3c782447a425f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `378f4985a74ff9b3063c692ef00b88220702001bd9932161ee86d2f84c043158`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8471b8c26ce86b4707d8ce98152bc00d06326edc3875865340192fef897ac73e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f077ee554415cb03a3c171e0d40795f1f9abe9972b776743a0bb00dea4240b8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd5705405c811bd76912ea6ec86db5a6b46f204a3534a00b38cd8dead4efc971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bf760085b65147ea1966df77f48cdde43f092631f5ce249b4e9ff0fae8da240`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41bcb778319a763dd1c1af0e0f39411442a316bbd4279abdfad0257031c747f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bd29a51233fdac41224f97db699750391b4a64306b2b28abc1bae3e927fce29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61e5edc0cd8217f5a7d13bead73b2a3f18fcf055197e61ee76326db948e14186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3847ff9451911d8445c90c12f71bd45abbb1a17b6c985b335663ec081819804e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efa403322402c14aa2a208dcd0e640e2cf775ac381398874c43350c5181b1812`.

Only the boolean kind qualifies. The fixture distinguishes a true boolean category from its independently true scalar category.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
