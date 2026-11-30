# Independent review of `math/big.nat.mulRange`

**Verdict: FAITHFUL**

Reviewed author commit `b86aac4` against Go 1.27.0. The fold models the unsigned product of the pinned balanced recursion, with zero lower bound taking precedence. The review covers the empty range, maximum singleton and the pair ending at MaxUint64. The corresponding theorem passed the scoped kernel audit.

Pinned Go and Lean agreed on 2,112 fixed and 60,000 generated rows on darwin/arm64 using seeds 17, 2718 and 65537. Seven independent literal rows reject fourteen incorrect observations, exercising signed and unsigned endpoint boundaries, coefficient symmetry and limits, aliasing, panic and consecutive square thresholds. Word storage and allocation stay outside the value-model scope. Long nonzero range products, large reduced binomial arguments, roots beyond 256 bits and other native platforms were not tested.

Run the [reviewer control](../../../../difftest/math/big/int-combin/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-combin/review`.
Evidence SHA-256: `3f261ebeb1b38fd16164c3e3012fe90ffd62cf77db740a7df617336f0ad9125c`

I independently replayed 2,112 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `4a18b20dbb8f71834fabb34f9bd465d1d886fef2f2892ae30af39720f970c984`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ebbef7b66fa080327201620d50e230ebbe853946f673185faac0935782adf20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af57e0b1bfd20148617781d85ac39e7a65720f7cfcd1b4f904dde02f125a7cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6dd7ec96195dc91bf50095e807189d62051a3106017ce55438832a64b183ab4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `545baa835a7735aee5fb93c002330352bc35fcef18db86741ed24ccbe4e0b40f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f2b85b101e396140c136ead9d4af7d2c845bef3839312a59909194d5884de6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89496605e72beac63ffcfe9164c9e6214d88974ec5d07295c776d7729882c0bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `863807a042b0f1d32b4ad185ddf10cf64c95fe897111457b552995cda11111b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eaa0f64524feb0ad29edf71c498dd5c0edaa96fcb3dfc86fc7e4ecacefa071e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6bf57fbc9fd3503ca8c0bd025318b5ce0035b8eb94b5fa4e4d6f4cbbec9e059`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a728274a1ec4918d8bd2bbef295625ef0e3ca9110b52643363febe399a54e74b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfdbb77683d1b2d33535561fc1f7a46c902b154092e760b02b9ee5f619de74dc`.
