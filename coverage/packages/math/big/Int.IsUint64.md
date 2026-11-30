# Independent review of `math/big.Int.IsUint64`

**Verdict: FAITHFUL**

Evidence SHA-256: `8e886950d45bfa032e1814d3398621b5be3b507b5f4cf95dfdd9d77956f66b95`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a64bd0812e9f0a8a9a001153199d772f29be7be7f3d8475d7445e933f50f5ee0`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cbf11b0b1669eb81da8515d213f75d9475adeea9de01cd35aa4f56322972f2e5`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `16275d8d929fa781067e9bd9330364fbfe5e39af419a70c813daa39ff437ec79`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ed6d2f3953c407049691ce56b457676a2cd4afa2a5c792b621b1e75ea6244f07`.

I independently replayed 1,428 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The Lean word-layout replay covered both 32 and 64 bits, and native Go exercised the 64-bit layout. The local models, Go drivers and controls match the reviewed files. Previous digest `c5be2b7f8e2a6407107d1ea9b28d86e3fdd90137600d0264a2beea38a5e48dd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54559b6fcc8b2eef69272fdd55d85c4a2395219e73f1d2a294600fcb66d3894d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fca5f5e9371bf9d3eccbf5057b1da10335eb9a1bfa2ecdcb09d79f70e6c0da25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed29294754d451db677a13fb924f0393b64cea641da2b446ee7450b1865d6721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f92a30f8e481f5def650ccc28449cb6953c6faca6eb9fe9c775324a4eb22036d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccf1c0f91b0aa744239e78fca3ad84885809ee6e24676a2c63c707dfa45da8cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e962c8759e426583d9a6155d1bcfee9809171e7d012cce4667bbabd432251503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfe3d57853e227dc196ac4fedfa80d69533be128432f1ecb566587e009bc240c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fae51f6919c8e98f8526013c90a34f00c0ac326c7a0543e8465b60ddf29f165d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b3e8ae0eb6deba22ebfd1412286cf5f1dc55cddb0cedf2d881d5fbe3b3769c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c86358a6ba616b56f72a0db0c785a5ac45cac780f0db086fd32aa8e847f75e27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf974390dd7a2a4f16c8294684587b5a8d3d1f87b441ed1b0661b9fdd3fb2690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d24ecffe19bfa4d45310c2ab442580c6960ae7eab176ac11383c9c84f20168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `197defef1cf8e662bb0ffa9c34741bb23f5a208113b31e9616a6984b99189e4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f292468ad6d19654f0cbedff61562b3bb68233378cc422d356af72fb173745e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d35aca869cdbabfb8d0329dbee15320c53f1ac6f9cf73f1d92a0d9e34e7081aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dd59017bbf8a76ad41f40d3537b6036fb892fca3d703a088fb421879f54e764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5e132e4e228d79a8fc8d184e786df04a1bf3304f5fdc5625aaafe38dcf542f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a7e0a35b68fb9c856655520a99c42881e79cfdb23d4f7ca2fdae8dab4607e04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd3e4dce2f33d1b97c36c879b707fedc59d7c0b9c3603f79829992dd5026d088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e5b56110ef55a39752b7f571c5b66771ee71fb5bdd75706f2690e515924a8fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d882ed9cd8d711fb51ce5720bd543422956c9f8ac8ae1d62be9e586de0fa811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce86a06459be43a648f8cfcaeb6ed3ac52d286ceef975b1cb8eda098f8c2dd0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeedd648f8bba8e5047852c6d50fe1488011664d0b8d7e2086c3ded9b9553f88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aeafd4c8a24c5373703f00600e548bc61f8bfc2803ba4538aba9bc2d1b69ef90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e7590f1016b28dc90194fcd75c0f2bd12ae32b62ff535de0acb038ec0110aa2`.

I reviewed evidence commit `4a6cdff` against Go 1.27.0 `src/math/big/int.go`. Pinned Go checks the sign and represented limb count. The theorem and independent negative fixture distinguish this from a magnitude-only check, and the larger-magnitude fixture checks rejection across the 64-bit boundary.

I ran `go run ./difftest/math/big/int-words` on darwin/arm64. It passed 1,428 boundaries and 20,000 cases per seed for 17, 2718 and 65537 on each modeled width. Native replay ran at 64 bits. The independent control at `go run ./difftest/math/big/int-words/review` checked five native cases and five Lean cases per width and rejected ten incorrect observations. Magnitudes are normalized. Native 32-bit replay, allocation capacity and timing are outside this review. [Independent control](../../../../difftest/math/big/int-words/review/main.go)
