# Independent review of `index/suffixarray.Index.Bytes`

**Verdict: FAITHFUL**

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Accessors.lean) · [Comparison](../../../../difftest/index/suffixarray/accessors/check.go)

Evidence SHA-256: `9fd951f80c55d9bd37c029879028adc1000edf53d16f462215087606695509ea`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72e86c449bc17384754645987cf3c0ffef062f0d129faea3737d53fa6ed051e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2993cd8db378f6244c2fa5bf1680648666aad716530a7e319d4bc43056a5d4f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9620884abb6142159f5e8247ffc388d8a2b7dcd2901dd09316c052a995de351c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b926ded29818585d007f19ddaa9de11868bf800149578c42513cba7b6792eb7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83c6dcd7d54520a041bcb9a40c3e798ab1ef450537f3bcafdb6b00f83b89679d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `588e11a1af4ef5c60ca92b952e67093800e3f194ca212e684830f3978d194b2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10796b26548768418c1afc86793e788d534854585240b99830fd2d7ff0583ade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60951bbdaacd7d5d79f7591a8d95cb95244678554be754620aedf825cc114726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `036103e10576a275e6d722f0e75d92fbdb37056c1fb0d54fa61b1608ab33e669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3245de421ac8812baec60342f5a7e2d69517ca9f5e60bf8a7739a67135add7a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19f50914dc6671f088f0275f82266ed518b2cad28eceed2a5441e05226f9bfc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f992b70b7603df190f478e5b61423d437a5caa7a1e536436417f7879719e3654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b47f4788d7d5ac4f08805e62a6d16798d009929cd477bbdf1d50dafca159141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bab314d7ba306666de6ab4f9786f752ff83efb55e386421cd1cf13e403866dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f70f9e5d6191778d56a408653af68720d7e2ebc53ba4b4dbd90173827dc99c38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b77d06c1d4cb052dc1028d95bd3bfc34e5ee1ce8317fd9d3ad88727030faee34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c764fcbe78c787ec38a3078c830f16fce78c4cee0aa821654da20eee47c9c0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1f1b4490c9eafd6450b0f5c7d3aa2aab06728046a87e0efbc0e3995ae39898c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36191e319ec78797f7d3694faaae664dd2f9e445570f68a5dfba5c2f6100f0c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51e846b64be296510314eb0293957f110ac2de5e08297277dc2b8ad59e6292d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f37e3964ed0b733684f081320015a3f8c329292001d3def4b52088b9bf94a06c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33514aa3b3d074db2a4f94e2f6f619cdee93a02cee1aa3a089511f6087615c9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfa3cc2c549aa6f793a18eee41faef6f09d24e40d3f92a37d4e92cef7215fd3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c99d9e7b6fff6fcfe29339fd7bc9253b577c8485244c8699b8e36ec10b36dacf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0fd64e924841958611b4d15f232d35d5e9beaf035dd0b54c9bbc405e6d193d5`.

I checked evidence commit `f00c370` against the Go 1.27.0 declarations. The method returns the original indexed byte view. The fixture observes length two with all four backing positions. The overlay checks alias address and nilness without mutating the documented read-only result.

I ran `go run ./difftest/index/suffixarray/accessors` and reproduced 56,448 boundary inputs and 20,000 cases each from seeds 17, 2718, and 65537 on pinned native darwin/arm64 and compiled Lean. Six independent literal fixtures passed both with `go run ./difftest/index/suffixarray/accessors/review`. The checks distinguish signed conversion, selected width, exact view capacity and nilness, index and nil-receiver panic classes, and backing contents. The scope assumes legal slice headers and sequential access. [Independent control](../../../../difftest/index/suffixarray/accessors/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method returns the original byte view. The native check compares observed alias geometry, and the reviewer fixture detects clipping capacity to visible length. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 56,448 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `79fc0746ea0a8a3abe5d60390f3af8049992b052108c73d83314bac30d0ce4b8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
