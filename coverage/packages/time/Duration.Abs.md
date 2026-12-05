# Independent review of `time.Duration.Abs`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationNumeric.lean) · [Comparison](../../../difftest/time/duration-numeric/check.go)

Evidence SHA-256: `980f70cf69999bf875a1920cc0a7799d233720aaba56a22ef6fccd577eaffd54`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86a2ea242c599c789865ece4103c809e90b165b1024d32a665bfb5b3bbe0d243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d364d8d3c662668d5ee0f6bedcfeb1f223e8be676a031d4295921484639378c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48bee76f3e3a92ca9b313cd3b3ef603bab39434e82911b723efb128a49bac6a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38088d5e4199b6021587eafea890a2f936d4d3a989db4907fc9362d50e6a4141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec89230851521645cb0268c487870fb5c59e544a394346cefdfebbc68223463b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2617dc8e4ba9385c369969a370c2d96e5f27fb7ff48e3c5cb8fe63159ed16554`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1235cd90447aa8fa7688737fca78058052222d3a879947df1c70763b8d3f8a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `872925f10cf26e6d27a7018753a5720487a84e42d6c3ac134cd01387abad4fdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630f5f98b522f080cd64e2a5477135c860321cee242ab5dc251248d39c80a953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43b1909baf7ad5beb504a8dc7ca631e80b42487c1809be7ed190ff8398cc6e7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2795114ef900b22f7c98e8129f0163e70b286d55177188f19d69db52b6bb92eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da6f56a7d00d76a8b0f489a6da5e7b82f1ccc88f94b176d2939a137fd78925f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1552ed57c23a858f0067887c3003291a8257f7780d040b38c959fe38a37afa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eeff5d86279af3bd31b75d8a3eff7fb1ecfbf634ec6546315dc9e33bd15cdb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ded9b5e98dd60742ddfe64c109ec57dc96a0540fbea4464d826b9caa34075d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f7eb2b1bf95f226d7db98fb9f5e82b3084498da2ee1ebf98f96f9500081b29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a60a70360f0dc303ef6ab510eebd7d25a74eb935acc901569af7d9e9f711daf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62f9708c34f77722bf248e2c8ebef2affe134cf36750ce68e378f6d84ff6e92f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e9dfc531c52056ee9f9b938df8e2d116ef5624b1e6ae89def58f1a5b2c64651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8547ab56b117183bc28dafb34827eea31ec06eb201f92c8137e7e4408d5c6bed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c5e28c7bb374e2ab80e8a1fb0ae5d20a2cd9347e63f3cefb1beece551e6ff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c010654bd1d113cc1b06395ed92da029d93cf347c665566e7efc24846e38f75e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af84079e44c290670f7c60e5a5df9cc67c7f3144d4e7e652e151c6a450315292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0896e8f3ec56541428107ec296580de4865e1141e97cc75157018178a4806e30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39a1fd5d0e9e81363f4ae3c655b8058839e78c7661644d26fbdc102d79fb74ea`.

I checked evidence commit `c98bc74` against pinned Go 1.27.0 `src/time/time.go`. The source special-cases the minimum signed value, negates other negative values and leaves nonnegative values unchanged. Lean models unsigned magnitude clamped at the maximum. The minimum theorem and independent native control distinguish saturation from signed negation that wraps.

The direct pinned Go and Lean comparison and independent oracles passed 712 deterministic cases and 20,000 cases per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/time/duration-numeric`. Nine independently selected fixtures passed with `go run ./difftest/time/duration-numeric/review`, and twelve wrong observations across the group were rejected. The modeled input scope is signed int64 durations and divisors. [Independent control](../../../difftest/time/duration-numeric/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model saturates the minimum signed duration to the maximum. Naive negation fails that witness. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 712 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `9b02a1573fcd933ec4b9b85ba1ce0b1c27061d02a0f46bfd3fa2060933a8bf23`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
