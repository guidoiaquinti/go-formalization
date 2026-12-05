# Independent review of `time.absYday.janFeb`

**Verdict: FAITHFUL**

The source switches from zero to one at March-based day 306. The model’s theorem and the controls check December 31 and absolute January 1.

Within the author scope, absolute seconds, absolute days and century words are uint64, within-century years are 0–99, and March-based year days are 0–365. The scoped Lean audit found no axiom dependencies in the six registered theorems.

Pinned Go 1.27.0 and Lean passed 5,124 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed. Ignoring weekday wrap disagrees on 3, reporting standard month numbers for January and February disagrees on 4, and applying only the four-year leap rule disagrees on 2.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-fields/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockFields.lean) · [Comparison](../../../difftest/time/clock-fields/check.go)

Evidence SHA-256: `5bfcfc6bcdbc932da24cbdb3cdd6a394de721b3b4f0c064eaf50892d0b550847`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2459226a61588a9d7a6bd228c8c12c86ed5bf4e95c974c5cdfea59dccbc99488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a6a9d4c1f95f10b9bc5cba7045ec76b071378f966560dd122ca05a32ecf33f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36e27c2051ebe40bee7e676e09d190e24057830e23a5f441538dbd4670df2913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d4394561fd6311d5b7dddb8d5120efa907278f148f8bfa67217c3115eef498`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd521f2464d5cc5bb2a18020164a09cce92ff18342df7e95637f1bf950e592ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea96fa81303f54f073a38ea75b68cd5c8b4cc6f643fad3c815c8d6b2bf5db6ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2563028db8a122e3c53db98e529f4e456f6925a8cd69b0ca48f231e3b58100c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `615aa7a2cf5507c45cf49cafe485967f0f73171305e797423c5333d5273a1b56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4eca4c7aac658ae54f8302b6cee60822678683ad065684c0c531e3a06e27f30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39901e7d7793a4db25a00982304d9201a6acb1a7aa2f7e243259028fe4568356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `640eb74401830a287736717be4bf03368f9c0f5ed2565022ff0625ef818dc107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9537bffb5013bebed2f5f49b58001b851785c72c89c69d1300892fe8efed1a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c55c61818705030a311b0a5c668f512565670f3c0d058f33c1ac4cba112e97ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `751bc26340c9c7102cdca1d784e6a3bea98f5673c2bdc5e93b18c7c10aa6125c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a24bb3fd8dcba3d8ff7c73044cb0ffbbcbb6f086f60ce0712959a7a887d445a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e67aa7efa6e4570a09a79f597c7b0bdc1b4704338d070feba93c505079ed183`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3d1904759f6555cf0796900085a2056656d2b2bd9bdf3c121dd12bbc02b524f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0720793e31d7762c71407aa674594ef10de672f0dca38c11a9c5580244df7c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb870cf658b07ec9c87355b4aa5837a6bb641ae6546535570af70fdb1374a11b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9f13129ba7e28f32e2031e4c0be8aafd47d5abb7b4ae1d1928935268bd4f6d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86e8bc4df12e4223c589b1cc2ff9be95ae16dd9e6c5598c85bb9f1cbaf2ca2c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a73355ecd022c2b203971778fff7690ea727aa0ad628ba9d47bcfc762ba6bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5a646363a06995cdea8676530082300841538d4216d4b3502d2bd96ca265319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1911d5b54e07459bbf71502a78cab764c2bd9aa90d078e690a1a07b67f653829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b6a4d00e7242b550a94afdbdf540b12ace581efa5ce06e9c3ec86d5cdb193de`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model returns the rollover flag at March-based day 306. Literal fixtures distinguish December 31 from January 1. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,124 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `5aa83f02e0c33b2db0e7fd9e2cfc98479bf2a1529ce33ff91f8efacf689e36cd`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
