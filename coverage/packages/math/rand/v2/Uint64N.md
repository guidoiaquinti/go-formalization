# Independent review of `math/rand/v2.Uint64N`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-bounded/check.go)

Evidence SHA-256: `30615fd89039e85778f42d085f6082a865bb5c7f508c50948bc6a3b45be58f72`

## Independent review, 2026-11-28

The Go package wrapper directly delegates to the uint64 receiver method, preserving zero validation. Lean proves delegation and the native overlay runs the actual wrapper with a serial injected source, capturing exact results, panic and draw count. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish taking the first rejected draw, retrying an exact threshold, miscounting a source panic and drawing on a zero bound.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `b2f30e4ebc54859a94ab148b86ae2972deecbf335a2dcf3ff127acf516507362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58dd6a35397f737529ea5c14f8d89adabd9d25a147175046219353c8fdcd7009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adcd553b01ea79e3f5dc850041a696562bd27e9ca8fbc8807f1f5fc65c85dd60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5c982a521d7297a767e02c31d1545e7ae7138e9fb6c03966b48a89748617bd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a92dc4ec18fe730f5dc5315eed804fe98528cc4139de9b5ae2842af9e0b079d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `657f2138864a6884012289ed4e01b66f09b73223156c299bd50c44ecab41964a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d96ef8ed779fb09165ec3e8adb0520a3e15e19a09f87dff57f52a5ce02057ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fe141375c10f7ac3c91104645e53685bbc510490f8a06e9d98313de9e1bc8d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd7cb4c604e9f79999473ca82b569dc9d469c7bd21380825080a1085d24ea35f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4763300043b8fdfdcc432c1e667b697633889e911745b7742031f4e66a080a6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff8763063b63d622a4a1c95d4b33686d9c1de00214b0d0acd07cfde9220f20a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b543bb131d5af553a2ade920078e04948f3cbb8778ad7751c2a38607d060404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98f957412a6ba7092455378beb94f7ca24796a8148faa102e0b45414c8620224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e96e15fd16b2cebf440ea251d00a62a563e940a06e08e343accffc5bdd38efc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bf7cf429b1831dd7059b6cfefd31ef5fb7e9bbcdbbec9805422b9cf3d66bd58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `269470d95a938fe25a7a0b113af3f0b6e10bd80d75052324bdfcae77f3cc17e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5130e471427fd6b802119cb065fb9dd37640f6df5c9eb3c7ddb6d23673247cf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90809caac1903b58a10bd8585da556623b120b83fec8f8cacc641d30d4d2d7ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13148c0fd29cd3fa812abbe0b3f9e8ebbe952af874748ff242d0e869d2c3d8b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d63d6c0a233192dcd7c4a2068e193009ccaf5ce38bf809c927db48f0ef79112a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79d0054063bcfcd2162f692b44b009cc671b1db55715e98f3db65a1230d4c7f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c0724e103584bc1b75c8627ec7f89fe48835a270ad99e52cef7c833befd3ff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `513f722cee98fa562feaef558e0e8c9973bb4c69fb6f0b3e005a840ba1f0ef9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a468111fbf8d6e792b07ab9bece3a62dbd6592f7299b21d5ad54b664a4146c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88edb61b4d318f2440c90ba628290d7710e8dbf25d4a7e0babf8a50f30771ca5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9841adedeb8364770b56feaeaa81ac2a7ca8a311d01b0e96530d2c3126f889ec`.

Rejects unsigned zero before drawing and uses the full source word for reduction. The exact package-level Go entry ran against a temporary serial test source. All 61,536 author cases and eight independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalBounded.lean) · [Comparison](../../../../difftest/math/rand/v2/global-bounded/check.go)

The fixed controls reject skipping source rejection, rejecting a word exactly at threshold, failing to count the exhausting draw, and allowing invalid zero to reach the source. The test overlay restores the original source on exit. This review covers the delegated behavior on native 64-bit Go with deterministic callbacks. Runtime generator output is outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
