# Independent review of `go/types.Array.Elem`

**Verdict: FAITHFUL**

Evidence SHA-256: `f5ed9f1402c6a565e6033b84806a4138fcf44d7938b3c2e58fe819ed8ff0fa28`

The current Go 1.27.0 darwin/arm64 replay passed 61,008 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected twelve altered outcomes. The differential checks exact field and identity projections for nil, zero and constructed receivers.

Previous fingerprint `52c1d9a17b74e18e54a610715140e5ed8aa40a4591cfc6063b10662c40d31d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95be9b9968c39765c6178141f31331835b819e04f48ad1c2af0ef83492179504`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6467827599f120f4c5f2eefbf1e99c157489959324d1c972b0ac7a61ec4c5f63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38efc60f7562c78cddae2992fde45197302df0c0212390f1980c4827a6e2e8e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b7ad723aa4cc03d43e388e3d40832260ba098ca225d7547d30589b86ddba106`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b364070c351ef590d4c58bba187e73839c360a335c3312c62fa8f7f29c73c46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe1568b24140439ac9e412be867953de8d94b37711a7bda93991e260a70c817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcb5f8b6b100b2005b3917c7739a6dcb5aae8a5dcaaeda0d8e9c9c1d151fad91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `712d8530850bc0995874dac57ef7874781f4b5e20d35c9d36810a1c9baa62251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6925d2abb342137998420e7e566bd45403fe77833a1106479ce3a30193522348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eab18620d410cb4277eaee113d306d606add5b9f1d9a0f53c608249e7672d63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54a271971faa935123eb06ed9e3d1583584f623cfe376012e64e2fdfede9ccae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1143883c43667992986084888b1eed7e111e2d9fb69daf7b014615ba50b2e44b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a587324a2317f065f882ba76120580cb444a688e87148eacffd6da65a7bce865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55085f0fca8d15ff873cd2d88fec998d4be067acd5798ca921537c37c310e832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49e94ef4b254f309070a5993e8ed03d11816799f235129b44af0c0518c5c6bc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5437aad7f4336b6cd3155e33047e98e6ddd0a7f5ec5ff333d94384745227f867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3962165d3e609886b99bcde5b53bdae27859617513656c279c60b28ff7512250`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a143c3f5b5a2e3f00574ec1326a4bfb134793ff3652eff2a8d7c005b2a3f27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9757b5ee1e86b8a3868f0ffd72d1e63cb63ef2ecd979c1e4edac2979d968607d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d2023138871ef3e35950aa2de70cf20f2098cd0eba1754462b9d34c4079f59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68e07a6eefdb1e171f4d50bb618c1faa0c2f01d5e215ff219cd11f1180654d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f81bab0e3f1fa5eac1d105ef7418ccca6433a1e62c3730b9b2dab4b739308fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01b0969641b6d4c723fbfdb3a2201b8d31ea51c0129f4ca2a9885f50f7efab69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b50493fe3b94a6ae71c542f4b9434a659d94947eaa173dbadfb4644e9aaadc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f80f13e45365c12e10ac487087261e0bb7bd042df40613a33543638637f514db`.

Returns the identical stored interface, including typed nil values, and panics when the array receiver is nil. Pinned Go and Lean agreed on 61,008 observations, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Go/Types/ArrayChan.lean) · [Comparison](../../../difftest/go/types/array-chan/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/array-chan/review` passed five native and Lean fixtures and rejected 12 altered results across the group. The native fixtures check object identity. Lean represents identities by symbols and models the signed native width. The host replay used darwin/arm64. [Reviewer control](../../../difftest/go/types/array-chan/review/main.go)
