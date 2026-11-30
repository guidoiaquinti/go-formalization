# Independent review of `math/big.Float.setExpAndRound`

**Verdict: FAITHFUL**

Reviewed author commit `d5e790f` against pinned Go 1.27.0. The kernel theorem checks overflow above MaxExp. Replay distinguishes the strict exponent bound check from rounding carry at MaxExp. It also verifies the inclusive MinExp boundary and that signed underflow preserves the old raw exponent and mantissa window. The scoped kernel audit passed.

Pinned native Go, compiled Lean and the rational oracle agreed on 1,944 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. Ten independent state fixtures reject eleven incorrect observations. Native replay used darwin/arm64, normalized windows of up to four words, positive precision, six valid modes and sticky values zero or one. Allocation, malformed input and other native word-width profiles remain outside this replay.

Run the [reviewer control](../../../../difftest/math/big/float-round/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-round/review`.
Evidence SHA-256: `26154e3190185136e0100cfd14d9cba883ea7edabbb0f9857b25e7ea1033ed47`

I independently replayed 1,944 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `28f6289fabd261452f0b759bd314f8f1509b792d09ff9d5c794721f6377e8113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c08b55c583629b1eb85db23da17d5ad0d22206013363228e9c724a2bca1549a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d082bfdf233afd3a0c942bf3b2f917c13f541c867dc84bb6485c0cc102c3476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf7dfd0acd15f1ab0d2eca79d43e795ebc82d00707007ef4acab55a7c65e4ece`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffa44698f6b0bfda05cabb1f6908f08273d62083e62a5f21fbe2604efaf9c1c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eead5b55be75408757444d9c4fe431495432b8820a8c9e1da2c938353932c8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0b20f02cf6b3325d9a92cd28986e388fcd43e207c3f68789df17e7d1372d194`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c31f49075d8260eaa987d176bf83342fc5c39c5c65dd578748726acdcf2960a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fea1e32a883bfc6e1d351c679f2743d1a62906bd3e55230f02e12db50911b82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98309bbff4affb54495c04598a23b1679e863241db1a5f8b3fba730f98500670`.
