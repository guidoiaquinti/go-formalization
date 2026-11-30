# Independent review of `cmd/compile/internal/typebits.Set`

**Verdict: FAITHFUL**

Reviewed author commit `a466141` against pinned Go 1.27.0. Aligned valid layouts include interface arrays crossing the two-word bitmap boundary and nested aggregate fields. The scoped Lean theorem passed the axiom audit.

The pinned comparison used 3,360 fixed and 60,000 sampled fixtures at seeds 17, 2718 and 65537. Seven independent bitmap controls reject eight incorrect observations. The comparison uses resolved layouts, an eight-byte pointer compiler setting and bounded valid bit indices. The checked entry is exercised only at valid alignment. Fatal diagnostics and layout construction remain outside the evidence scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/typebits/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/typebits/review`.
Evidence SHA-256: `6c3b3684bc598c7444f3cdd2c85cc35f6a4f47c6b408f7957adcb82726e9d293`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0560c89f58f41888751a99aa72c25e4d633bda02f302d7c27cf370372ffca077`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0e2e8840253fb363a1daa360f9f1718281ffc5206541f80af27f99f8e0ed9d8e`.

I independently replayed 3,360 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `e3725da2e37e2d8362014fa5b1481e3864430af6a45230250c383cf4a3ffd7ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a2bca877cb340ca017a8fac17f297d674c567be6c62bc669ea5a29cf4b5ae6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b7e29ce421d5f8108db2201763fec84ec24cc0ef079609a5bdca4fcd68f3b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9761e537f46d96dc3c1a821001ee2a7b0a0a35f748a5793566f8151ea0b8e6f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55567d4cec2538014ddc41857310d62bd8d852ec7786855c85bccbd030ef1519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d498a692bee9ba597237590622e418a55ba7676db83f5c9cb5854234d10bfc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93900a71cf4aaad26e9c2ab4fd5bc3ef711b0e66423403780e7b3f6530803afa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2a6582355100b93e5f39c79370bf9f74d946cdfb005000e745e329e59a144cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `921b7ec94b36f9655749833a784f78696f7832c632a33b8712c5cd5e69679b1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e1b5e1d711555913e71c497ae9c1fbb8224714ba0d7b70785fc4cb250fd896d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `550b95701c9bf369c36f78623052290e38069406b978ba6f999ca24ca72d25d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50504555d8c2ed091826eb497f20ab2cade871eaf01771627669b9b50e9534fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faeb3e0a7b093e40817846dbe453a866c70e6554df1d2a1a2def1d92a9303233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38acdb8daeda49b78b2545fc5aab1dce7725c990b6523b496df59c0b6d5f4cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b0752da545c98c8819901a6b4e03552ba4b85c48e71e2426cb0b733985d0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efec2e4242c62d1e4bdece59b5a94d9e5887fa172162bac72de62fa327ababc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79f16e3f5ed291390ebd11a92a791202006f8278ad72d14fb2ed8fc2815b3b06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c99ec014a7ddf6343c8c91689f01a08600d4ca14f2e78f8f26b016d45deb6ce1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `110ace3668de32d4fd0764a0dbdfc5e1ae650df73262e24a9c5520e9321b11e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dda255040a717d7774a1db02ecf23f3c9d7781b4b55bfb30baecc07f7b6898c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c1b289c25dce2d23be8d20fbb86954c3e7c9d052d5fbce2c8795c707084c4cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `595ed9c710e79086f42a127e09ec1bf29898217780c49653b65487524d1c76fc`.
