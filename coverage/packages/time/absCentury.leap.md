# Independent review of `time.absCentury.leap`

**Verdict: FAITHFUL**

For years 0 through 99, ordinary fourth years are leap years. Century year zero is a leap year only in centuries divisible by four. The controls exercise centuries 1 and 4 and a maximum-word century.

Within the author scope, absolute seconds, absolute days and century words are uint64, within-century years are 0–99, and March-based year days are 0–365. The scoped Lean audit found no axiom dependencies in the six registered theorems.

Pinned Go 1.27.0 and Lean passed 5,124 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed. Ignoring weekday wrap disagrees on 3, reporting standard month numbers for January and February disagrees on 4, and applying only the four-year leap rule disagrees on 2.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-fields/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockFields.lean) · [Comparison](../../../difftest/time/clock-fields/check.go)

Evidence SHA-256: `311b03578dbc448f2d2937702a4b2037f3078d2ffb67a087a5c967e888192586`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a05b0d1118d519dc378d47d8579d454be913aa5cc85495a0948b8467d2811039`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d053390478d10ac6b49e376e231a5efcac55b9a46dda49a252744d1cdf690024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a482e3a72c3d303f9b692a59779599cb73bebdc49181d6ce3dd6f2fe99c6178e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bbb4fd2107a382d905d16c3300f688bcf2699831eb99017d9d4ba42c94ca535`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1ebafa776e3f93bebe2665d6ec8b75bc6a077ae4ab4ea5724107eb969f2a83b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c0b303bc85370a96defdcadd9a133df408ab0f48381a4b4018a34af433e8729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3803e3c5fc331459de6ca4185488a6d4ea61b84de6ee7000a507a8014fe3a797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b89a9c4848aa448a3b187f249720fa3ba6311c373dbabe229946cd0c19992ed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b454a4ee4c0d42543a989b1e94093c4c25a878de64c79331c40031745020d81a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5940ddc6d6ba2c2b6e5ea6bf15192bc3e73a8d39212b15822da24c0960e32045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68078bfd01af17ef6df4b1ce37494637ed55d34cc5e97c14c7dcbe21e523af4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c917986e205417c505014a8ec54ef4324b599823d23e24a3e1145a62f194b5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7db7b5146aad198903e48160b1c0dec434591db84a399eb36cabedc345144ef4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcccad21828cde1591bc46334a8fcc16a425bc31451069c7b6745b756aeced8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69048642b0d603f6593fb9bb3404e9b3cccd949d5bdd628b36f2528b84069402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55610203ab1288a97f7a9b4d253e006ec8822b0f8f5e4e4ef43569710f2d0b6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `628dd80a4511ee6e93788ab31a4eb404febf6f7f98d781f3466bfd31486b3cc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84a30a211e4ddcbc55ce9666e068e15107b5c530c5ee5459a97bfd7186e5af95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca72f37c15c04a0460ffbb4017ffb62eae69ff0166b59fa1ab49f9f2d92935ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24eb2c8bf73d61c83118adcdf75ba472c51b2df5476bd6c1d51d4391c1b5e83f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2978e1120b2cb4e3bbe33061322819b8947683df9b294ae70d2d3d6f16d1f43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffd899f41d2189d3e496805037d0c64a8ea50497276b6b511adb3fbf01afa2d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd18bbb727e1dda7102e5e3b4b36e29a0a08f209ca06a6ed8cb68e5a81a7b6c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3635af7fc02f4fda2aa570c23483bf235d9129374c9f35e9a5eb9e04bba313b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60e406e7c5b2a1ee7cf8bf405af27f3f89e93abbf44c478a835af92443b6ee75`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model applies the century correction only at within-century year zero. Using only divisibility by four disagreed with two independent cases. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,124 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `cea6b1f5c2fb50eada7c8c09cfe28c0c974294cf10b2cfed81ebf25c8327bda0`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
