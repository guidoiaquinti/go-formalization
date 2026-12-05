# Independent review of `time.parseDurationError.Error`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationParse.lean) · [Comparison](../../../difftest/time/duration-parse/check.go)

Evidence SHA-256: `382af7b7115ec029de9d2ab3f9b17a750795c1a94f224a4ab22865855491b1f1`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d93a88eed3c2c19e60f43823b10a3118d0f3088e185b803813a515b97a17165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05142467d5e5a4f0fc18f5f9c358c4143d6752c9d9f9589ec6a8d82a9c033a3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2344fa3d0c35018462bbd004b162a0bd2f9fa8d133abc73bd49b57197289c252`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e62be9b5964193b05dece628ad615ccaad46378727dc80ee9ddca73c28836e00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da15f3665ae58c5bdf941496d93893e3373a1c4aec3dbbea927f52dffdd7783f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eabce4164891cfd1ef1e9424b2bb4387ea7391790211488ee905936f2bae1fdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2679acf918620f6a5a7eb2afff8691469f046c761260a9b9bc088a7da72dd21a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fcfd4dbeef5767b1129f7e347e2e1ab4e62e001fbd4cb09b0713b36e92672bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `735540f18956114b94636dbdaa221d25629280bbc3323966ae6f0b26bde5af55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f19fb5596f6a197944b5ecb20f1f898ae675582ee87e7f9603cef4b3707e2438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eff7de09d32ffea7191af1f02105a708f171e93936cc281fc916f5d15fed909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba3970377f555116b34951e6df633ed9dd6e351324c404f0138765de1f9c5382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1e2e8625d2bea360600517cec9b240dca0d89a6928709a682c08bf01deed1d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7403f61b0972790eda203a41eb155fd45f67edbef6f6f1133be6647347971aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02e8d0a4f9959e6bc7438aa8957b7c17cb80cc5cd056002b8ce8c06e247bf659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a496fff08067c3087cd29ab9725c6342c30a30559885bf7e60dff9b6584abd19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dcbd90dc13b24db5230220450314cada4db4aef70e10fab8c7ae2d6d29d65b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae9ba32edd9ad6a52525b60dd93865363d120a92142aadfa764f9b7b821b63e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `614429affc1f24f733b884f7119639c721aa54832e03a02aefbc0bac0513e2b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2830dc11a70d3d5a6319c18b9f9d1376e79b31899950f668ad038b2e0312bf70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0346ce7860b8d01343eed678a8202ec58dea57896da2604cbeef43c4e7e3011e`.

Combines the literal prefix, message and quoted duration bytes. The pinned source accumulates integral and fractional duration components, with binary64 fractional conversion and signed range checks. Diagnostics preserve raw custom messages and escape input bytes, including valid UTF-8 and malformed bytes, using lowercase hexadecimal. DEL remains literal.

Pinned Go 1.27.0 and compiled Lean agree on 310 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise fractional hours and microseconds, the signed minimum, a malformed unit, the replacement rune and DEL. The reviewer checks reject a changed result for each declaration. The formatting claim covers nonnil error receivers. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/duration-parse/review
```

Previous evidence digest: `ae8b63c8ad398c4b7b99729620ca5bf3f0afe5bb2ddc6ec531fed6b7d48ebe13`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model constructs the exact literal prefix, message and quoted input. Omitting the prefix failed all four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 310 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `483615676b95f064ca49c0606feec4d1d8dd771725a814fccb8e71b633127a93`.
