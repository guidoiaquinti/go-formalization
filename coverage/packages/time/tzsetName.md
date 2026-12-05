# Independent review of `time.tzsetName`

**Verdict: FAITHFUL**

Reviewed author commit `53c6eaf` against pinned Go 1.27.0. A bracketed name preserves a malformed byte exactly. The suffix begins after the closing delimiter. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 1,324 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Eleven independent literal fixtures reject twelve incorrect observations across the six declarations. The comparison uses raw bytes and the host integer width. The direct bounds observations track panic occurrence.

Run the [reviewer control](../../../difftest/time/zone-lexical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/zone-lexical/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneLexical.lean) · [Comparison](../../../difftest/time/zone-lexical/check.go)

Evidence SHA-256: `4a3a80e15e6dedb9a355a07569c7abc006f57846e8f2f86793b6d0c5a8b2e69c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5970381950a236ef5325cd2662ea2827a42f8c762c70f879c2ad21677a48e267`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6764061f29dd1aaeef2a69073ca183145d73e8d4f617149149d91f275e372b95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ced41b833b71dc9cdf12306718936f695a47c792db5373875333bd8da4400f78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f76cca7d91e24ca21c08ad080f4a0cb1e849948bd13f492cec3a0dede6e9d93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4e0a2fbc7be2e4b17e933636c3fd42835ca7f8195ecd2e1af06b380d5854518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb7403962cf5352897103eab0dc0357f9fd06b2dedaec93c5dfc7f3cfc17affc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e4dddf70ed38322c5ce79f5e6c664cc094607e5a95eeb53e40167dfc6c2b33a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a36e5f1c96a7fda81617e89e2e1acd8da5f26ff2d615d490865b72a26b564657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f85e655b15a7012f6f79f9416612c50c34a0e2ecfd965bd1cc5a4f415572e4bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5981511bd9b471f83ade62fe07c0dbf88f20a2acace729842a1d8283f6227cd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c39f2d6264907e6851c6e84c14c4935a1c0e4f863401b31068f8ac43cee7399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b95068588c1f594d02b27cca8a185d354e522fd10823e6d0fff37bed64b1d46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `205b3b429d2663760e5bf27ce276413865d81d22607a549e7dc0f3b2b57fe8b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `800043216ff82125fb4393190bfea84d14901f7f0f6c927584ca2129fa7f7ff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223f6263a6e93f50dee938a4e80ebe8a3833d12823783a88369aafba0dcba0df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063270b2d68e8619bc3998d27c384b630bd965a9fcf7c584b4bf72522ad396cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d57ea7faab20574c2c712ee1799eeb527bc025d1a3182417235746332b0a218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `731f94b28c4c1d2b252040b27a9630cb7d8e15f15c2a2f73673ebc50d6313daf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c602398e2fac95749e14275fc8eb2b40147443fdc1b5b5768e9dd2be44301486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9157818f2d783c5a4ad4fe7c106dc3b91b05676b80e2e09e0be145482faf21e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9087f59b723e0f55f3da0d36e141586029309ccd53c44fd69fc7f4f2904c4e08`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The parser distinguishes bracketed names and unbracketed delimiters, preserving the raw prefix and suffix. The independent control rejects replacing malformed UTF-8 bytes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,324 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8d695188d514a3aaf420530035ea185425a43a175776b0b22e93c65d3fc8fb38`.
