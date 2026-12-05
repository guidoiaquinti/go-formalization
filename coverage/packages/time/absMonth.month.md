# Independent review of `time.absMonth.month`

**Verdict: FAITHFUL**

The source subtracts twelve only for January and February. The theorem and controls distinguish the absolute month numbers 13 and 14 from the civil months 1 and 2.

The author scope covers the full unsigned day and century words, with regular calendar subfields for the standalone conversions. Native civil-year conversion is parameterized by int width. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 6,954 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent literal controls passed. Omitting day-word wrap or applying the leap correction before January rollover would disagree with the corresponding controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/calendar-conversion/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/CalendarConversion.lean) · [Comparison](../../../difftest/time/calendar-conversion/check.go)

Evidence SHA-256: `41b172c0419b7e02bb63647096dda86d94f4c532772cec6c2153be6e6f152768`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21ab5951382ab6f919253db47dd84981bd2b2f16e02a8ee0a8109488ac009e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8de0b59ebd18fc2a12ee0c4d0e2b5f8b6b0f4afe10860b99e51abbe138b88cf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb55b55b59f137160cf7d2ec15c88d9f847ffe6e07e7d641110ccb0da715e1b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64dc52e54e7e2e9d8a157651664b74de07e4d6acb9d04cb90c7a0db3543bf971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a7d034a5bd26af8b3a8065cf1b334a14093661b772e438c10f436df665d6898`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `087fdedd84f9e7713b84e0b3e3c63f427b30b6c05a8d54aad9ece81e431897d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec386c8c75a07e2dc55f10826af0bccfeec1ae607505aed4aef0742f21a1e3a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `921addd0ed3ac258c3e475d5d554aef4a29f2c097963bd532fbcfdaa3887720e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a05ace96b108db14f612802a53d5eabca0b050d2fbff1a5c821dd8354f5d9402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17f43f4c6347f0aad247acbba0e4845e135d81767078db59e87c1d8e879820d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5bc2acb49b4df07be359f2a8633d5e581aaf003914687e3f2cb95f7a99c5217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78372be115513d4293045ed5616f068223b8c0d0533930a1f5df986a2d2162d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `755ca5880ba7a23ba0473016ed4d9bd7f5351574b76ebd4c825f033f3b5bbbe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad8ebacd11289a8ebd59fda4828a29ffe3cfae9ad4ee3cb977c8a92c0799d186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed17a79050b7fe9450fc671b04b28f351afed5c135de1a3d993899a8b0d87cf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f501591be351987b5945104f9118b3a5e41bacbf804937727a44fb617996bcc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e393aa9c0ae7bdd2356058a23b3186d9f4017b01275ffbb9c2ad340eef28fb40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a779c897150c41b1700b4f63cae48f32e6eece6bfbecc206277e93d5b6fac42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d5b1f3344e4c3117f0e4d5fb35a8f1b454fe06262ef2c2fc63a4151a1985083`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65be77a19c79aad6d0895e7afa92f00d318bc9161055055ccbfe127c51d1827f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18a6698910f41f13e8bb3ce8016cccc0db11860921a4eda27112698255c7bee5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d02bd1eee5e1a3ba69b82d194d2e81311bb46b78b090eb1216fa65b73214e865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95e30d6b91d12837f28ef597c0745c58ac4f51420b38f06f534cb7e2bac74ae8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a25f147a10a593ee376af094ffdd38ead001e50f03dcb87e84fb74a132d82cd`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model subtracts twelve for the January and February cases. A temporary wrapper that returned the March-based month failed the January fixture. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 6,954 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `3389058338b785088e5ce31fbcdf714ffb2a56b242ffd9941e43ee69cff555c8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
