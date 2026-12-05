# Independent review of `time.tzsetNum`

**Verdict: FAITHFUL**

Reviewed author commit `53c6eaf` against pinned Go 1.27.0. The decimal token 018 consumes all three digits. A minimum of 18 accepts it and a minimum of 19 rejects it. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 1,324 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Eleven independent literal fixtures reject twelve incorrect observations across the six declarations. The comparison uses raw bytes and the host integer width. The direct bounds observations track panic occurrence.

Run the [reviewer control](../../../difftest/time/zone-lexical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/zone-lexical/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneLexical.lean) · [Comparison](../../../difftest/time/zone-lexical/check.go)

Evidence SHA-256: `4b1ea5d74ba1c8a60b371a63aebadbb1de89c50d56100d1002f99afb5df75bd6`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eda40f14a887f4c2043fb7aa15423ee8268b202ef57f5b463128da09472c7fb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7ee9588f2122d6eccf57c993d460c77ef0f672160ceaaf9a38e546014eb6e91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a81b2339e046018d39bdc0f62e91e92624fb65703fd1e144edce0b12cb3b4f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed2079e38bcf92b5954ab77e1d5cb25c6735b7981f3dc5bbb3f523cad21d6f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d868c47d84075807f94e44ffa6f735bf0b162a04627f4681804fa4288a85cb7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ed12029364411d6d14246ba3ddce15e97e53a88f48ad36284b00c95add9219a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4958e025c99a91f019fb6070d95a8cb312496556a17f0dc88f8095983e090d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef6e9ff0a5c3aa154e38fb9943a78bd4932a5c47c0f2e4db2f4a1cbd57969de5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b3a383223572138b313c01066fa96f530a78c84eba28871fbb8d4f8a9695924`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c880340bcca4925b1cbd5a40346687933e7511a7a4b579f9a16871719d2006c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daa25123d16c205a2fa3c7c9f116e6b67c739a531e5de5fab185461f57e7b9c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d9bdef0439914efa29302088a570209fe401fe9e1cef174e2393b7811e07e7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30895c4e38732b5d94b80c8a77c8fdaea6db43003f23cbd713d8a4a7b8cae6fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1901402f0c048ba7f5a2f75c4286492e0e32aaabb8e28cad456b81d835daed7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a96423ca4fed092beaa889b777d0403c7c626c9588054ff4d28c3a040033614d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cc8cd352050a647b5facfc3cd25b928efc3f6b0a675f9a2355d148cb93ca5d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59f00523d065b860ac9b6dc1c4b846c4c42e482b5bc10ee5d2e6c15f7ef54d4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08202d9c7bb302e1f6d8b830e870c8cd1ea1c57fef18a52d9b63315f63d84f90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32b8827fce35449918bd8e04ac46556d5159a0f4dcb9ea5249b578fe34c0515b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f15eddbe830a1b228140172a5f6a8bcb25df640fb026bd5fb9c349aea0dff240`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70eb9d1af9d738f490ed8260b47fc060c2da7d72efc1578da13cc6c3823d6747`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The parser accumulates decimal digits at native width with the upper bound checked while scanning and the lower bound checked at termination. The control covers a nonempty suffix and rejection when the first byte is invalid. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,324 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8c63f312279c2a8866f35124e1ca168dc6523a7e2b34afe3010149677e969411`.
