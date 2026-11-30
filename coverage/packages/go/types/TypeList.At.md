# Independent review of `go/types.TypeList.At`

**Verdict: FAITHFUL**

Reviewed author commit `11c0a2c` against pinned Go 1.27.0. The zero index returns the stored nil element successfully. A negative or out-of-range index panics.

Pinned Go and Lean agreed on 60,630 cases using seeds 17, 2718 and 65537. Five independent fixtures rejected nine incorrect results. The Lean model observes type identities, nil slices, bounds outcomes and the ordered prefix of yields. Native Go checks backing identity. Panic details, concurrent mutations and arbitrary callback effects are outside scope.

Run the [reviewer control](../../../../difftest/go/types/type-lists/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/type-lists/review`.

Evidence SHA-256: `654e9289ecab26581fa4ba77e83b25b7be6f27e7acdfa599add67bff4c18744b`

The current Go 1.27.0 darwin/arm64 replay passed 60,630 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected nine altered outcomes. The check distinguishes preserved slice and element identities, nil and nonnil empty storage, bounds panics, and early termination on callback false.

Previous fingerprint `8d84c687eaa023200414b5e902e7a864daf0ffbfc86975d941078a6cfa2f07e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64be1e336bbaded9a1f02fc41a92caf7a5a0cd53d3935fdfe079a0eadb58c48e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3705020654306db41aa764fc50f49184a54747ba4d029e3e7fb1e2225c04565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d41da69dc8c538f36ce7fe303cef5ccfe66603d229a5cdff6e80815aade68d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e3df3ce5874bc5b4f3bec97a38938565f46355c6fce9da7e9ffabf7c055a685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1f31cc3c6e3dfb4eef03efbb19ba29ea4ec09f0e80d5b6649fd7401d2e44f24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c0225375429b0951aaa670580c4ae3323966e3c4059a65375e478a535fa4cb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3bbb58d16f8be69cec41706ee94528f6227787dbd5d8a9d23e579f10c22daba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7427ab77d19ad5deb245a25df2e7f686a4b2f6cad5d98ad473fdaf89505a62c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c82f926fcf33a04f6ececa2a1a628b5b948fbb0a7801b3ae529b39af2c4aef88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `251fb81cfc9a169ac7666f5f9e72e50557426e1a85cf0fd791b0fcefdce115e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8b47b0fa662be638578f633cdbc6b874de5b49efebf232aa50e1e52f2c6d9d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c48bf0f19f3437d63f3b53ae4455b7364bb27c294a294530bfa03180a9e21174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8c6d1187c47a113d837753100167fc27474f5595f4076b5abb75f125138a966`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19c2ea826fcefe9dc7473fe0cbcbee813711257a7210b3af78c5d5bf828925bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c96b1ddad2ae233b54b7f35f1a8646e505b62a4e82cfc9e2b78d0b562a255334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `259846854ea0caa2090e3e1ac518a38f534568095bc20ea226c9065fa23d8912`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de976aaa6704c7c663d1318b76a96ad148f9e7c32617d618c18fbf3574b2f481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `605b5a3bdf7c08957a8854bfe2cad75a03fd76ae39657a71b33411ed04f8e532`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e990c984f2c2b9bab2a1c877862a4ee609dbe55ff0c8d545c8b35f9b918369f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `313bb568d5765e2b87ceca5a7b2b20badeef5ab2c85ebc2a5a248e208486d727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f458276acf9f717131013b0e74ba800a2ab9fb9eccacc2a3d288c2e8f58a81a7`.
