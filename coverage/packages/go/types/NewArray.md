# Independent review of `go/types.NewArray`

**Verdict: FAITHFUL**

Evidence SHA-256: `6e797c29dd033845ab94f93abdbfcc62c3d01a20e5f949be2c7f85c4b3eac05e`

The current Go 1.27.0 darwin/arm64 replay passed 61,008 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected twelve altered outcomes. The differential checks exact field and identity projections for nil, zero and constructed receivers.

Previous fingerprint `1ddaa390bf68118acda4155e318c8969081d4c1765af7255bf8fe2935527a53d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42491bc1b410ea5146d162ad5207edc19cb79775de1b5ddf8e49afd9c3b871d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97da6855291c63d2249d350c9b7da33e357b4aa5e8f0f0e74e81f87c339d5ac4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00fc712c4725dabc6c69c2ceb5c3df61aa17172ef1eba8a7ea9997c025296268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebd344824a78053846b49488e84765493adb05c3bd8efc82013faef712dec964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deca89f5faee855fead86a30cd3d88d25e508a3744b3267fbc370e6d8c704a0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a837167410b30f7db0712fa1b07c903c052bba346e0fc1c373cf176bed25def1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11f16d2ae18c5160411cc9fd08e4d0f16fb338ce69c66f2806217c652d6dbf51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93514bad23d5a87363fa46467334a0d9f062130a55a6e75e8f027004a6b6adf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb8c265f8edb3166633eca8cc5eb1525e8c70173be71a1a69af0dc5e1bac6ded`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4603502c510690c3bc5c2a16cdd604b2a013fe17f9c83ea2330a2996664828ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c3ae130170040c0a8f93a6cd1a4c10a78eb28cb2d7b81bb3614bc55b4c1a35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bffb7453f5ce83b835ae8448d4b9d5d3cb3a072f77cc4ccadec503d7ed281144`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50878cb26e661dfda5f86935124fd3e076762cedcfa16c5987a77a85f140ad1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70561bda2261dd0f3bfd923ade05fc665302212c31caacec7fd049eec3014812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a96bae93130236dedadaf2aad433e55b1ffc18ea598ed09715cf69e5eaab104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17642c730ed363274dc7eac43978d99cf0a33bebf8ce3fb2da216fbeecda0aa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b3cdc35735e43721518756cb237d26ebaede0855ab544140ec5ad5b4eda8388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2a094c03c1c1cffc7b2c44051cf47df77aa47d950e76aba731ceab8ab80f32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5edc8d53c5d50761acd6171d1d820edbdc33a527eb95706f8ed978942825ee9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6690ed20b080d6f61e778ccdcc5d522416da57cf9a455e38dde98326d841355b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8890078818ce0398caa083cbc3408108da757241efae9f277fc00bf54bb09f89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `674334efeeceafd59d118fc1bef5d956a27e537be5a7cc35e8170a2ff0179466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81ffa4763e40b2434360ce4e673f05ac8cff02f7d4de30b356a39e2a7b01ddd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `817f29d6dba81ddd57c2bc91a271f0f1ee04bb63e4bff0f99e0934b83212746f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001346e31d36171bfc4045144949f201ce9f1a935415a37317689af7c44d5753`.

Preserves the element identity and the supplied signed length. Two native constructions return distinct objects. Pinned Go and Lean agreed on 61,008 observations, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Go/Types/ArrayChan.lean) · [Comparison](../../../difftest/go/types/array-chan/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/array-chan/review` passed five native and Lean fixtures and rejected 12 altered results across the group. The native fixtures check object identity. Lean represents identities by symbols and models the signed native width. The host replay used darwin/arm64. [Reviewer control](../../../difftest/go/types/array-chan/review/main.go)
