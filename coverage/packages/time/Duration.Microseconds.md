# Independent review of `time.Duration.Microseconds`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationNumeric.lean) · [Comparison](../../../difftest/time/duration-numeric/check.go)

Evidence SHA-256: `62e8db657ceb4729ac7c49a7a0ba761a8a23d7129f81f0ab79ee7d7d5f9c8b8c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cb1e4597954466efad8c7bd41b3ff651bf22e8621f96e18737973f29d008abd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961421a77059a5615a8225b528957c7ee37ce416003238896cecea97ac67cbec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58f09b877446e425a0fb7626d97cd0099992dc573662d22130a168ab4731218e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59c66396799f7f0fe2a28959a3f8d76a317d07b66c7cf9864029cb2acee8652a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b597c775a1e8366e90691359bdd0d16a127836525d61fc74efad50693d06eadb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7538bb893db99c74ee037362f42d1967f998fa5270ba9949753c3700d3d2b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8604e861262001432b463ad067ade720969d183501aeab7cdf7e92ee24a159f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16bdbe23a5f0fb0e99314467de49069e7d527eea1c7547e5a648d2c47b841041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddf70c6857a275ec850c0c4e845b6d7addbc5dd2fda176afed0bdceafb44c937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b26d4555fc3d38111a0b72cace4124c0f0248ae5baa8a74f7290317fd8f7539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41c52fca91c8fbf28b1929112c10760d2c47b31f64dbbfe484ace4315197d351`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ed090f073802203eb5e4755697632b25bfceb5bbe268d40c2e5094fcdb4972f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52bc965bdc90f1f98cc63471a87a6ff99f39d9e6e49462c20a40a6a2f12be1b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa610531655e467590212239c305121702f677f81abec2d5373ef2c5a1d99eb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1f4aac4018f1090f6330aa62eee03e80d6e407241fb2087f77acfbbb148f312`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d067e516686d2fe1cf3888eba89e00d084615150599a1acd8b6897cf2aff296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cef9614a060178fb6aa0af02f01247c2e7882234ad4575e48806ef117ea38cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd240a65e4ee271acac20d0f018e4b914b6e459366a7d5557ea3cd5aa8c6cf34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `618e19580a58d753fa07b4253561bd6e49b4590897182a4f09abff27d78726dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aab7e80e6a1a53d5b88ef7ceac3f30e9c571f5cba65d1af02d3d1d0ed296a810`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd2c389218d7f32c9bde88aa4459d1d34c9ff8409775ee0decb3f0ddac2a5d2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56483f4a6aa115d6f34e1d51f2176daf4559064ddb2df059065b7fd247c01aeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50a0b9dcc0542d99bc96f87718e5b2f970f38eb239b97dae3a979e1401139564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b2d456a4ba571e28143ae24e524fe16211d9bba90bccbd5b835987f565ae78f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b1ed03a53c4acc7c6bcceb86afd79b6434e9af046a2096f89ca123a2ecc25e4`.

I checked evidence commit `c98bc74` against pinned Go 1.27.0 `src/time/time.go`. The source divides by 1,000 with signed truncation toward zero. The registered theorem establishes the negative boundary at -999, and the independent control distinguishes it from floor division.

The direct pinned Go and Lean comparison and independent oracles passed 712 deterministic cases and 20,000 cases per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/time/duration-numeric`. Nine independently selected fixtures passed with `go run ./difftest/time/duration-numeric/review`, and twelve wrong observations across the group were rejected. The modeled input scope is signed int64 durations and divisors. [Independent control](../../../difftest/time/duration-numeric/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Division by 1,000 truncates toward zero. The independent fixture checks that minus 999 nanoseconds returns zero, rejecting floor division. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 712 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8924334af31b5056e67ce68b8a03cf37638cdab947763c4e7455393cdf7a6702`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
