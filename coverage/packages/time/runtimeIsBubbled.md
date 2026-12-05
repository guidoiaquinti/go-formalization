# Independent review of `time.runtimeIsBubbled`

**Verdict: FAITHFUL**

Reviewed author commit `7232683` against pinned Go 1.27.0. The observations are true in the deterministic bubble and false before entry and after return. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 12 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject seven incorrect observations. The scope uses deterministic synctest time and a single sleeper with nonoverflowing deadlines. Live clocks and competing timers are outside scope.

Run the [reviewer control](../../../difftest/time/fake-clock/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/fake-clock/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FakeClock.lean) · [Comparison](../../../difftest/time/fake-clock/check.go)

Evidence SHA-256: `4a50609a0bc10e2d9f27ec4437ed18c8352ce92655893541786b1fab53b8913a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f332cc25fea3a3dca26f5a957339d36d39ffbf90d2ec9058e9a8ea0787d4ea17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9844a2a7836e468ec1d36cbe972dd2d893a428795902d76cf7b230522fc49615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12266f417dc9dfdf2abf5588ca7200705f60096858bc982f9b44bf49103fc98a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `316a748456fe52f2bb30b82cf4e4365089ae899ee279114f29e2298bb4717f45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fb49c62edbff1401c6651a825dbbeb46b512f7829641763b62c07d8ee21ee58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01a0b74a881f0b35d99c44005ac9a57c931a8da51d50e06f63aeaf7c9d1421db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce1ff768780d92af27bfe4a167d171aae874f248b291e684871a4bb1b681c38f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7331f9365ec3ed03d8e8bfa33c1a0a1402ca3afa09f472e57bf7b7113cc6274e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ec82bb17dda32272f1402d1e0e91ed05702dc3e83c3f5f95d785b358afe0e5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1a8db5b3c59f37311e62ae68b91ebdaa06e33c98bde3bc066c68b9eeeb1d5c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3b3256a36f5d0bb8f6c819c49605743e0c2c924522bc14c2aaa5769d1fb876c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27af9acdba61f28cbfc982a69ee52c691254a38df5f5f6a194f64ce4b6a60d71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d474e09456d76634bed886616ad278aaf9ade97893f76dfb0a138c7c949c5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bd61047152357521f03d4a3d4476ff6dbb80560c652b6325704bd7e8f23a45f`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The runtime tests the current goroutine bubble pointer. Native controls observe false outside and true inside the synctest bubble. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 12 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8fd2fd0e7fc96926b594907bb8a8b54ba74f08050d0ce5cd06c6e77946e341fe`.
