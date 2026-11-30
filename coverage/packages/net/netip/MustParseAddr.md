# Independent review of `net/netip.MustParseAddr`

**Verdict: FAITHFUL**

Reviewed author commit `0dfd0c8` against pinned Go 1.27.0. Go panics with the same structured error returned by the parser. The overlay checks the concrete panic type and fields. The empty-input control distinguishes the panic from an ordinary error result.

Pinned Go and Lean agreed on 374 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. This includes 48,000 constructed addresses with independent expected bytes, of which 36,000 are IPv6. The scoped Lean kernel audit found no axioms for the four registered theorems. The independent control ran four rows and rejected five deliberately wrong outcomes across the batch. Run it with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/parse-address/review` from the repository root. The unmarshal receiver is nonnil. Zone interning and formatted diagnostic strings are outside the claims.

[Reviewer control](../../../../difftest/net/netip/parse-address/review/main.go)

Evidence SHA-256: `74b4d2a9d27f1db2831dc4a2c5de5032449bd3959c47b181c6f836fc7f0e96dc`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `126063ecb45488c4c287177444f23ea0c07ee2be4f9d01ca6d52159b689341e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `692430fc8be3b2d3f250746407a82b82550d673c86743bf057cd6fa14f63e15f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4143ec24802d5d4ed93a0d05ebe5d8fdebd91bc5775032d75255eaf4304895d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb2a9ef04b1bc554d269e0267ddbae5532ba4c86a2b868870de5d000d84f2eda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c6cbbf3a1b53da072ce98679b090c73a9f685d9e2b3ee3eafd6e9a7e1881547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26e8873f9a274d8c399602d08a8fd1794fb08b7cc193e5831649a2f2e5feb096`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ade67539bf37ed2c6fc26bd039e87c712f27c68598418a31ceebad34dc844943`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd46d2a6494c9cd29aea7f4d2d64d4848003dac721a12fccab6d2bcc552da63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3092bf60e5fa538f82e3c90913833e6d4c066db2a64661c3ef186b9d4b499742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4778c086a876e2f64f106974ceec4368b0849a2fe3085cac124055aa0604010f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f98f117a645127c540863ed0dfdcea2d07906199ee488cd48f5c8bc8c2a693b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2de30ccf15729a3d0d85646d44f343a4b9f84c2cf7e938a5e500d24a7d36d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1673af4928af145cf6c688dbbbde57b5dab98270518edd222bd6ddd6db5191b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9afbb699caedebaf7c9fb317d003624eda94cbc6558b696b61ac78f0a66caa50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22de81604ac5436dcf4f8761c0ed430b7af99750de1824f40614b47d13e70822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eda0adaa9ba61c93101b92149ad7c19a1de8a883099f6807162b281d61884ba5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4897e648f939b3e780b559d779098a5ce1e804ac8e0ed3f1439bac266cb4aedd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80a91f549f11c59d4a27563bb5e3ed90b9a86842a7aafef83539d9d32c186639`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d53bc1092ea9211e1d1ef9ab921e55a259522cbcb5054f89ae9cd7827efd9868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c15fe515fcf4ae1d0a2f472290071cc9351004fce68af361c95cf11350981738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f141ae6de93264a1a6a888f92067144351e388ea44b116d12b9370e2350babf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7457974713779adb24de8cb0e291aec80d1666927616290c5ad15470c0e11591`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6299a39e14f4b4703625d140a8d00612a947312aac275d11c7204c7edb34cab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af14b34cc4aa5fb1e736851bcfede93920b1c1637ba913583acc303754524e2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ede419014661dcb55fa5c591412486819c71a9298c8c5df322e018e1e0c8055d`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source raises the concrete error on parse failure. Returning the structured error without a panic failed the empty-input control. The differential replay agreed on 374 fixed rows and 60,000 samples across seeds 17, 2718 and 65537, including 48,000 independently generated known-byte addresses on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `e0170ae14881e29f3c32da5b56b426afa388fb1f7cf3fa1796af2343a944c9a7`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
