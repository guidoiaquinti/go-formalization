# Independent review of `time.separator`

**Verdict: FAITHFUL**

Reviewed author commit `734e225` against Go 1.27.0 `src/time/format.go`. Tests whether the entire signed shift by 28 is zero. A higher bit without bit 28 still selects comma. The control detects testing only bit 28 on one row.

Pinned Go and Lean matched 7,920 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed and six mutations were rejected. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/fraction-components/review` after building `godiff-time-fraction-components`.

Native format words use machine width. Fraction scale is compared by its raw binary64 bits. Generic fraction parser scope includes raw byte slices with capacity equal to length, with native sentinel identity and no bounds-panic payload comparison.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FractionComponents.lean) · [Comparison](../../../difftest/time/fraction-components/check.go)

Evidence SHA-256: `46859a40b1b3992b663cd00c548bd70dd3cc1da3de9f6536569c6c872c4b7714`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23b66c0b6ddd9def569673ce85b7cb49a6db130d9a084bfb80a9798c2824f451`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8f0a2a57ea8a201cc97c8a18ab1fdd95a50744088f284698604472f12b26723`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c66c5ec1de372ef039e5a41835354ead1a3d9396cf033ecb997c2698d359bae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b1ba08f1dd302d961bebba4179ea3e26ae4c6005afb81f7b36c8d8d7a60f8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `610b25d148bce28e73059f8a6ffeb273eed93879ff0a5be49ed878106a104277`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebc3773a97571eeb51e967c221c2a0d768b123538d8e09c61a53263e308e55c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b3d9374bcdd1bb3fc07605c81177e43c6a2812aba279fe4c772e4b45a426b67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3395d3d32b106aa870723fffed4bb3691897f321823917c76d588e85b15ce443`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c71f8a579f6bc595312917778a8282fe37f5b7b7e469c8c71f6baf08d1885b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `551c9c9d6f7bdd21ba6e369ec5f2dff76522fb446ea22b539ba1e505c4d424a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75e22d9911dd4567ff43b3802d156dc3d89724fa048f00dc21f6c8619ef5273b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `857975d5df8cb46c5642d5b0a7ed4344af9323b39a6ac3466884566bec29eb92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22b307b1092d0db0268f89be288e42779b81f5dbef53232e27811b9e0deac719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b288bc2d7e94b6301e901dac84267a41617bb61e588f5312639683ccd50f35fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `326927607c51c2c09a008e97634d4a23c88990cf0c6006c6a868af68a0793aa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64ecc1c53db87a5fd36c7e53efe558ae25a9abe7b8756cc26c0080f20d1d2cad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e917c309fa880f8c6c282031169b62fafc7984a6845f95399f79891001f2eea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f28158970dd82a24afbed7cf35e91c54df7411097fd1c92b09498f31caeb1836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a48e2472c727a0ca7c2d0ce62dc1cc69115316373b878fad2087b589853d9f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b10fae7670b7b5d82e8965f1c6b1173fd02828e71cd4418ff8ffc4afe8a9350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c35c54c2d7b6d4ff24785b40cd31c22ee859ea1aafba14d9593bb83fbd54a635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `734d6d19fd20f3f771264360232e466eaa24c7b9033bff1f30c91a4fff82d93a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a52cd61870987f15db539991ae93da7e4fdca33a78810b872226c391283692f`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The separator tests the entire shifted suffix of the native word. Testing only bit 28 failed a high-bit witness. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 7,920 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `c3373a1a7651dd969268b8ab3c474cf2e32a20cc806a0e7cc098c98710ba2e8a`.
