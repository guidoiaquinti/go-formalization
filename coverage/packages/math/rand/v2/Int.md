# Independent review of `math/rand/v2.Int`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-word/check.go)

Evidence SHA-256: `e14486861364fdb86ad1ed23a291445c9ec8278419a1c6397d34265d100508a0`

## Independent review, 2026-11-28

Go delegates to the current global Rand Int method, which the Lean model proves by reduction. The overlay uses a serial injected source and captures exact bits, a single pull and callback failure. Keeping the sign bit fails two controls. The comparison covers 1,152 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `f809c3a665609de1fb0547ab516b6b6f25da1a70a041f4ca4639b70c2c855716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c1eefcf6916f8044883163c2d6217b28f373bd37d389114c108c6f915d1599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a908aaec496b0a7435717c94c6274d7c7ffdccf567339cd28342c469f9cbefae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc63dc777e25bcec96c2c1f50cc8aac233bf864400cc6371d8dc9e5c7a176971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9f4ba92c5b50406e71deba795af04e00c02fd1853ab0349bc5fa16d496bd624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b2154400b120f1ef955df959df1d326047bdc151c17db9a6a0fba0edbfea08c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c7d4e5ee572f8b47cb96cecf15adb7ba557572f856cb6cff7a0015959a110bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d870c350c4dfa9f6c9b27a98d4c23e6e241c8e2ab5e1df6724241c0fb3671a47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1796b8e74dfd7d7584bbc0bbf604e1d84828e4619b038e06bb4b08218b7ada09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `413c3f58320d9bf929d91e4705311685ddaa8cdcd5af73406ae7de0389071cb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89470dfe4cc5b34f660505ce081bc45ad689d073ff96437e2ad75ffbf4345a7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3b366c6f3718bb459244029f7b2cbd9d0c4940bf54201e0b1e6225089fe7f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6903678a1c84a9a7383420484b7d4fc12288f8decb18ec7ea7d4adbbb86930f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `387d7fbf885074647e177ca213f9a64e3793cb0c9e71e2f539ca205d65c5aea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b934c8dbc29a4ba0c3f91337206bccb040d624c39041ccb4d7532f506b7e08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1064981ed5c96467918a7b111f7d6809e848fa4bc831f3ec3d43cbfb2cc5cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de3581b6f85be68752c2cba5ce2db796e937f3f0cd5aba07357cd888e89a47c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e486bf6b016262e3612dfb7f2c632e017b1d655311263d689bcead9e9fe48062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8b67dc36d725220c1e0f71d92c56b269c34ad248cbf19d9635cf6fd945d2bf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `540407ca6c33f773253c88d203a7ee691fdf22e9101921148e1f8577e0654337`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `979e09d6aab3f613e15bc0fd1fbfb3cbf2e60b369fa9aa24ea7171221ced0076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47560bf4741785338a89345e6fb1126eb42fe93168e7fce78a58c86d45d29fe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd9a60da5655c2fbbb8b4eec9c4d127ed2f6d85f20d4c462c47508e81fac750d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5c07c3737e8f9344355b7cf5d1c7ee96ca9714ab89ff8840223d541cc7ea169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b3223609d4566ec076ff295403173d8518f50e5d0b1868109d4d6d29f1c508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c7f3ce752ab72c4bba3ecf1f52ae802e0f5993a0d1c6d615caff5c69c866acf`.

Retains the low native signed width with its high bit clear. Direct native calls with a temporary serial test source verified one draw, exact source panic identity, and a nil source failure before drawing. The overlay restores the global source after the observation. All 61,152 author cases and 68 independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../difftest/math/rand/v2/global-word/check.go)

The review checks the delegated result and source effects on native 64-bit Go. Runtime generator output, concurrent mutation of the global source, and native 32-bit verification are outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
