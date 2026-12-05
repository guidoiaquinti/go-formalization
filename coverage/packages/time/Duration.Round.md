# Independent review of `time.Duration.Round`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationNumeric.lean) · [Comparison](../../../difftest/time/duration-numeric/check.go)

Evidence SHA-256: `202351904ac5474cf105622e3fae23ca13f11b286a0ebb4812804c824cb8ffd4`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e352771fb63bb13e7ac5f095089025e00a814649006f59ad700aa54987a58e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8c8cb57111041e1e0313a859d604c41ef1278eca901b8a79110c04a46f99443`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63129c026c0ae4787c9adbe7f75da74016c2f114ae318baf8d92b7257d564506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c846a6016169b94e19f58b7a6b2c0a1ba5a99f91c8fe90cf47f3d8689f554792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd40c9d329a52f8e93ea90e99123bb661ec2dceda24d24ee24dbb85efe58e495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `320e3341805f2adf8ee597c749ab73f0c35ae6073f8c1e09e7936c5d7e61d7ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70268074f8ad99f486178319b916b33bae22d133d11dc8d7225fcb61d42c01e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5d78d0f51f1e796302ae58e44d7b053fd919a890b02cd0c47bcf43dba4c34e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f157bf02b7df8cd4b675f3358cffc04c50667db01274038aed8ee58656ada873`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b385ab4662fbd870175f239f6d5961b9f99b2d1d4174e471ad4f10bcfadcb50d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b86434843634ad818fdf51295b90a419712ef0576b0b23c186e6edba41777f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2493ea20e68960ccb49ff189b91d3db69571846d284561366ec811efa46af011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc3b9e2e683099304ae984999d82a6aa1e837ebefe9cde0f9a6ecae1e0bfec3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `317b555249e0e4ccba3907f1e56c9018839c341bfae28145c8496ca38ff0a857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a07171d82481264dda7bfddf08b57532adab86ecfc75737784fb42a0c6d5b11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `560e031ccbc6d3d290b816ca3a6a5f58f9aa4b1e20b8a4423a6e371c9694e62c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `564c94d0f27596e06108608a56e6a44f45f414653fab9b6a8036d838a24973c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e6fb999f0c3da035e08d4fd2fa9952efab663af4529e820cea44195eceff105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3054c6cd0630fbcbf69f15c7320df33782794a1b2e4142a32a5ab49e37691c8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15578167bb39d2f7ece2e8e5875499a05a566db7e57b5634aa9cd2c9fd1a9658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f30e829500d9b15b1a8f2a0a2d6c72aed2182b853780849056f0a5ee12c8b2eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9aa5a681190454b23da3bea44cfe841514622402f59097b3b6345a8f2de60e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `624e13638c6efa29a01976dacac6208d9fbdbe06806019a8d946f1042048ed6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efbaa5b3c0d2a4948a863d96356d54f64aaf570b3f11f73b0b6dc3b62801dd23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a410b461d89ff4b40a7ecbf4f3f4185e9fd8d2f62f545b4fc552ee7ad44d373`.

I checked evidence commit `c98bc74` against pinned Go 1.27.0 `src/time/time.go`. The source compares the absolute remainder to half the divisor without overflowing and detects overflow of the signed addition or subtraction. Lean uses unbounded arithmetic and clamps to the signed endpoints. The equivalence is checked by differential comparisons. The registered theorems cover the nonpositive guard and concrete tie and saturation edges. Independent cases distinguish both tie signs, overflow wrapping, and a below-half remainder with an odd divisor.

The direct pinned Go and Lean comparison and independent oracles passed 712 deterministic cases and 20,000 cases per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/time/duration-numeric`. Nine independently selected fixtures passed with `go run ./difftest/time/duration-numeric/review`, and twelve wrong observations across the group were rejected. The modeled input scope is signed int64 durations and divisors. [Independent control](../../../difftest/time/duration-numeric/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model uses absolute remainder, rounds ties away from zero and saturates outside the signed range. The control distinguishes both signed ties, overflow wrapping and an odd step just below halfway. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 712 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `c89053cf7f17b4232eb134b4184d7e7c2c6beff1cf72be8e8534de40e8172deb`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
