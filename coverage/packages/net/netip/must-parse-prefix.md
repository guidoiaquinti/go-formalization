# Independent review of `net/netip.MustParsePrefix`

**Verdict: FAITHFUL**

Reviewed author commit `752e268` against Go 1.27.0 `src/net/netip/netip.go`. Returns exact prefix address and bits on success or panics with the corresponding failure category. The empty-input control detects failing without panicking.

Pinned Go and Lean matched 574 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. Nine independent literal fixtures matched both. Eight altered outputs disagreed once each, and two separate Lean rows exercised 32- and 64-bit prefix conversion. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/parse-endpoint/review` after building `godiff-netip-parse-endpoint`.

Failure comparison uses structured categories. Successful values compare family, bytes, raw zone and numeric field. Receiver checks use nonnil destinations.

Evidence SHA-256: `de11606831d9987e4aa987205b896b8dbf45de7e49ba65622fd4454349426c55`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `006fb6d7aa615ba71aabdc4cbc90f2636fc196231e283f0724dd90996ea8766a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fca3a280ed0c380c40c8cc47856ee1ef577dcb02b7f35ba77d5d24134fa88e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96c78eda58967ea98f5a783571be697430f9590dbdfc1e95e29386b330196a91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57deea00de10e3715a886c2e12d415b6357820b23fde436eeeda74086f3eec09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e67c8d91bc966321a098bba7655c23cc93ea0c436c9dbab072b398ddf6fa399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b4055d87f08a54412aa764e91dbe83c0275984e3d550eec3b305315ce6b16e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92c2f335ce9339f7abee1a96ee52c40db6d9c77b5a4099a0de3038bc30e3a9aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f854a088529400cda6f12b62afc640b218c85282419719554ba38cb812aa160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02947151c62ad1420a7a4044329af894090814a028511fccfa561ea1d89631a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edf548888ec6b856bf70d527ed915a70ad92dce84a145d63855ad3b9722f6889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5364f78a0d3a8d56909440d6e4cc86303e70799e34cd9d5ac780704def18e8e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e584f359a322e7a200ac7a94ea7e464c32f811dd18202d2f430a5fd0479cbd92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dce571b31d24de5ea940eeec441cf1ee51540829472701667287b72313e894a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76cb22f794fd3bbc367f2bb0c233e183ef9495cf82eba5fc7a357217ad28188c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93927a851b59a53c8b08a43407845f773c592ccf2722a2c307fce7f86ab359d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0c0ba0af7588375fe08240bc00a723fc30fc77f83e9108b273867db230034f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e42e30d87b7a2b3bc2d54940218b8e84156fb1bb590b8700899d461b2fcb2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80f9c065f76eb1e3878c060df083404ec5b2da1e52dd81b3b2eecbd89cec741b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9670b08ce570990f8da4a7eafcf2eb4bf13606ed69a3cea5c70b7347ed4f7c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `120666f0f3528ff6c6b852354ca82c8a97fe10584cb444d95e7d6093f811ea4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd329575117ce94d2036e42b1ce9c2bf16818f9cd56455da1b37553446f35ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `498f77bb2245dd3a25ad4d0ee99ba1824ea99696ce2d9f42848ffa4373526039`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c97caeac799f81ed4c04843e0eec3eee86b39c04f377ecfb143201a939db1f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d56b2c35b7e581c9593ecb966b4066bfc9669e8425298ece55977457fe83f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e81ae7483879564296d858d086c9845c9f69cf9e6e6699122fc7187390b8c260`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source panics on a failed prefix parse. Returning the error normally failed the control. The differential replay agreed on 574 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `02501ecd5d6bb44efeb87aef8bd2a17338eb242091185937da237cf80d4ef206`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
