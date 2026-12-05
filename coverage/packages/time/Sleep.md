# Independent review of `time.Sleep`

**Verdict: FAITHFUL**

Reviewed author commit `7232683` against pinned Go 1.27.0. A single fake-clock sleeper advances exactly by the positive duration. Zero and negative durations preserve the clock. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 12 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject seven incorrect observations. The scope uses deterministic synctest time and a single sleeper with nonoverflowing deadlines. Live clocks and competing timers are outside scope.

Run the [reviewer control](../../../difftest/time/fake-clock/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/fake-clock/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FakeClock.lean) · [Comparison](../../../difftest/time/fake-clock/check.go)

Evidence SHA-256: `06a28ef7bb474c945b4d4bd2125a1dd6ba778311e9c1d6672cd97c6e4aa6a44b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `951286ce772b8b536e9cf3707740bbc777ead4993ffbe62b26f8d856abd4933c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `752dce81390f91e417d6c66321f549fe180c79febc8211dbf0aa12eb67a46b1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6bbf30744e880f30cd7ef76a887c3c727851c576137cbaa3defa795cd70aeb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f3c0b7a90f87d67d22b63d44ac6a3f256d7e72beb92536b021a0dc45128a846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77b9350d12e026756147a32f139b6a85534836e75a27ed713349ab4e659d90f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36e84e4183c83d182e4226349fed5776842ee9b10c81f8fd3b7f64cf96436397`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7662893ebf6956c9f883d3c346214625fa4995e40b20dd447d8e23145382ccb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8247204ad486a625d86484849787420f62debfaeca5fdb9fd72ae1c341a5ac91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78af62c1da8894e6efa31cfe26a281d8f968258f611b4beaf1f37181ec787dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62dc5591a968bd2343163cf15b1d673ae3e6aedcbe054c384343e9dc47f851a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a24088e9b5671ad4452315028e44467db3a223c10cbf547bbd1eb91b5915340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12056bc9ea02e93fe7fc4ed618f11dbdee654fb50c78085c4ee04a11d116aca5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db3d566f008b687c5bbbfccc0bf45a6f50c0c6d9566e4bebe8e961092a4c206b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `853dd0b4df8cc125e790cc74c0e6ded3c7ed84c0a1e4a8b7429c264ac54c9663`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. With a single sleeping goroutine and no competing work, nonpositive durations leave the fake clock unchanged and positive values advance to the exact deadline. Independent cases exercise both signs and rollover. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 12 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `352bf0562dc4a6bc1932a1809d2facfe4bb108005cf66af23ca120cdfe9bedd3`.
