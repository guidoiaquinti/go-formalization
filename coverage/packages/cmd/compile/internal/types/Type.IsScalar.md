# Independent review of `cmd/compile/internal/types.Type.IsScalar`

**Verdict: FAITHFUL**

Evidence SHA-256: `e09f9a5b5235798ab9915efd2fa1be19c00a3742748deecaacd3ae253fed1bb3`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `2b0729e8a5a437f33eff26ad081a2dced1920d06f37818c57c6a77b38390d0a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5716daa6d7b1c7fec206db316002b38df45ad710442b7a79e0f665c4c34bf997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68b52f2d5ef129dd2406664c8cd851ca5dd78d57d13b9fae734c3c34da559faa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af4cf165fb6595b3671702d76db11a0fb3beef8a3a935bc39baf7196f47d69f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a8742c5440cabbd93735399dcc8fbb0830c0def19e926cdef015b6dd5be818d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36fc90ba881e207d5710ca379bc23962dcdec57442b97120a2401029d86642ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0539d2019f3bfcb6085bd95bc3cbca6197be0ffac5923aaa807b2125df16030`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d80a3503c418d077041c23a9bb46f309edcff94123d6dd027f427439ed5b10f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `535a888993508a3f7593f51e44b929d7eb96285de1f39312ecb4c263cc95803b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76edd9d627f861b7060d21b3669eb3b2589df7dff29485f8318ae533607d0d58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e1aa22884c10e4479d9fd035a650cfbdc7b4b789e360af5036d629f6acff90e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bbec9efc579208296c5a0955461cef4cf48305e7de9d7d1c8459457da8fcef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6e325878174d3bf9114567ebaa9ea339a5a331d9c28a7ec8aa499602cec60d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e986196a8e6b0e2e95192089c9547b04dba9d07c5b4e2e7e5eaccd302aaad727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f8d1cf5d70434cdc0b92694eabbd49301ed5564dff3cbc4587d047f64f33037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94d2ff0a44df7c69ad02c3b31722997f4154e9768204b62ded0c2a84f2ecec66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3ab8849b32bf74ad89cb2a2f5c79dfff2793b6813cddbc05b5a2b2ea782531a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce9b5aa7b5115a35a9172692034a9b6cfd5a47bfa159977fcdece63a9f2e5968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93fd41d5538500d4a4e066a3c497bf26b4503e6e77dfe0c01a81e1bfaf39d59c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2830a0f48fc8c4a8869c4c88ddc0fd2a3cd54b72aefa02862a06a7434a2a9ee`.

Boolean and typed numeric values qualify, including uintptr. Untyped numeric identities retain the stored TIDEAL kind and do not qualify.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
