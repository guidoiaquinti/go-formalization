# Independent review of `slices.symMergeOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Stable.lean) · [Comparison](../../../difftest/slices/stable/check.go)

Evidence SHA-256: `576e3bc1462425dc67ecdd9f31e29d4a4807690e50822acc23f4f455d971c1f4`

## Independent review, 2026-11-28

The source merges two sorted nonempty runs with recursive rotations after the singleton cases. Two interleaved two-element runs distinguish a mutant that returns before the recursive merge. Outside cells remain unchanged. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `63af067bb089b7235e4c7b2a3bd15bc592890969abc5e5b8e740269da4377357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14efbeb71b55c2ca370ffbf9188c21b43b1690fc3f8b0aece03e358834081fe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6e608b38d4a8238d7eae5633c3d07b5dad16a216a24137a7211cbd32cff9351`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86cc40ad4e50cb384cc047191a0873b096f684b32f616681b259e2f563e0e238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ba6645297d6a4d2ca80e560794659bad82287d85ad072ba86285b2e5a22e309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6292210226609ac2516e57785f37f24f065267a933cb382a36a601dbc428ab59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ee8dbd620930623fc27c4b950fb2a7bfd00fc931baca12efe228e005026257f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d073da884aa2f8a1faa4b4e48c51317aa372452250a2951b9a47dbd81ebc1e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96e309057a04ccfafd60f3075fb222fd052a316322bd4a0001d0c3e9528fea3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `530688ecafc8e08a3b73b63a5f8a50d625bd288e8967ada5d1962579f77c0d42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b66c199666d7da391c67bd700a9fc27abf9b799b9b95c925bd61d11ea1353fae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5f0318c8b552d08e1f681b40cbd5b51baaa7cfbe27f8d69910b1d17f0274134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8888b25f9c00c7a779d37ec937ee6d933c9b0787395d31c7ea99aced62ecb10c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f440fac3e88e9bae704e3a307db7f8410e5caa6114de1e15f983a018a8d7bb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99c9e4da58eab779a50aa72f8cf012c1bc455fc3817c21a8267c1243957173df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f7d6be0d3300daf9983990140e970729947a35488f9c1bca7478fbdf5b7c3d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b3fb5603435ccb64156d0687a167c4cdcac1aa130c8bd975ad2e17d64e9edd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a88795130166d0b0926113a7c05004cc5ac69a8169bd99cdd98d17f2c557d14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0931cef9a60a74b86ee0e43e2d96b4776b30ca49d68b1aa0469b7b6224844b99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56fcbb951f74773998738cec9a1a2c8af2f79c52851162c07c8e41eb894fd0d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `932da98d2c6ee471d41371b7f400e8e73c4989af684eee1b6351af7b0fc5c8bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1409354c740d037757c50e4a37b52688f43da86d623d48a11ebff60bfc52da12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d26adc87bcf2e3fe344fa963d928f6018bdb071a8bfa850e82b3de6055301ce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7418aa9c853866af3251bb2a42173d0bdedf1f82f6744a8bb0bc08473fb262ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `652aa87e9ec177560fd05fd64134a1ac4c6b9521a1f9cbbb2affbbeaabbeccdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9db45ef1be136bd78fd26a2a2e7db6b644faf9089b4adedba90406b72e3c846`.

The ordered helper merged two nonempty sorted runs while keeping elements outside the chosen bounds intact. The fixed fixture uses different raw and comparator order, so calling the comparator variant in its place produces a different result. All 71,666 author cases for this declaration matched pinned native Go and Lean, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Slices/Stable.lean) · [Comparison](../../../difftest/slices/stable/check.go)

Six paired native and Lean controls rejected six altered outcomes for stability, prior mutations on panic and nil callback timing. The registered scope uses valid bounded ranges and signed values with comparison-invisible tags for stable identity tests. Arbitrary callback side effects are outside scope. [Reviewer control](../../../difftest/slices/stable/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
