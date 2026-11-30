# Independent review of `math/big.Float.fmtB`

**Verdict: FAITHFUL**

Reviewed author commit `55ff1e5` against Go 1.27.0. The decimal mantissa is padded to the input binary precision and the exponent offsets that padding. The ten independent literal fixtures exercise normalized fractions, shortest and fixed hexadecimal width, halfway rounding in four modes, exponent carry, signed zero, signed infinity, and prefix bytes 0xff, NUL and a vertical bar. They reject thirteen incorrect output observations. The corresponding kernel theorem passed the scoped audit.

The full author replay passed 5,400 fixed and 60,000 generated cases with seeds 17, 2718 and 65537 on darwin/arm64. The reviewed finite inputs are exact dyadics with up to 64 significand bits and 96 bits of stored precision. Native wide significant inputs, exponent extremes, other native platforms and allocation behavior remain open. The public record covers only b, p and x.

Run the [reviewer control](../../../../difftest/math/big/float-binary-format/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-binary-format/review`.
Evidence SHA-256: `8528615b32cf8e2fa7124d9de7cc7aecb850cebc70eae44f24b4f44e7f361299`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b06b304df77cf1b190b5c0b07542294a555bb0df4e5cbed50af423b25cca157b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a93f8484b5d20a396a252ebb1bdd5dba3a665373e2db47ca121ef0f3713137ee`.

I independently replayed 5,400 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `efacd511f4953363fee2540ab24e0ea7f3ac11a3e71ef7e11cc2249c78a7adc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63e93b51337cae0e7e180bd0f704f08a5d73f924b45f78acd18b0858c8d2d258`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f9cb4b26191b21295c16a8bc55df7f22bb1e0b6758e4b4934e769edc7a3b35c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23706521bb595a599091de7b024d23f64da4a0fcb0a5fe1e24b383ea2777b398`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e0ec0344621c431162b554ebc9b2abe0b924e20d9926831a4eeeaf9412ae9e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab47c176b1910b5a3219034ebbc58f5476a229dd36776bdb2ca4cba1f8b0c6ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af2dbcaf51451f51a2fca2b25c2803c9a4945d7d619db9c681ec4f581f2328c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11f0bda241f62634a82e484777a233e196b122e125454aeecbc0f9d69e6f8242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6db8f499b4f939527a6faeb20129ea9772f11f39291f103082bc051caa0a2e77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3179437144e1d9f95cf1859e77ffe440bf23c78badf45d0d74eaf43c675059b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afeba3fdc4a0e91e98767a3d98ff4bcb13f978467a9c351203bb279b5870ac22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f594dc732eac088ad8d2796f8ec869cbb062437a8e6ba63cef5b33f25d9ea34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab2f42b158fd5ba5cc6ad8a148eeaa75749ee13b5d7e5ac0439db0389e815a7`.
