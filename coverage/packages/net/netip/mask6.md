# Independent review of `net/netip.mask6`

**Verdict: FAITHFUL**

Evidence SHA-256: `5ff12eabdb1f89181d710b25e9942946b7c61daac86cbdb850095d40089c0bb5`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93aecd8cc2cd0c4b3b41570ce3c3a5689970f27628cca5b2d9fc27145ecf2584`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89efa70f18b747a6f0a6e51f7f6d6bf0dbf5622e04d89437934147493d75c01e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbe08ad37f68b0fe61613ef2f5ad9e5ebaae9c71a2331589fc7e069dd0eee432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `578d5550691e28e05f5a669d8c4c5b1261ccd6e7ecfdd363bcbb4b75459f077c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d5c85c28eaa4b5e28877acdb238addf556812416731bf94e50ea3200d75820f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a2ff64e8b67dbaa3b374ffa3513779fa212ea0dbcf7de6faaeb6b59c8814955`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5bacc21bfd89d51e779dd6f94d5f6cdefcec533604c2ceaafd6047695ee6dbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `690811f57a6d96a9cbf13de1a80bb6ccfb7ca1fba27e597e60934f8a25793680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d8d65c93ba28e29ac442fff1ee18df4a01bc8255ba2c3cf7921adc69c07bc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82bc8b60faddfc12f59effa60c71bdb37054b9eed3be5b51d9005851c9b25846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adf43a3c2dbf09517af24daa59f703a841589f7daf018679864f124df331435e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e0a274b60efdd75145db4eccc163624d96afa7f2df4d058dfcf4a193c8a0f7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d6a0012c1bb0f7621d138509b34b197edf9aa75d8eae48b23901ab797f8c23e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `297633d3428ad11262bdc6388c78dd90655d34deaceb2c2b8d38102536374e35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dba6e522cad420b1f2a69ff4e8d9122233177b74892f20221bc15e04f6f24a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84e4aed3cbb383996f967dcb1f74c15274453d41418c4c6b4ec3941ba002c43e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7d55b705aeb3ae0106c1468a9b806fbd916dfc241c6eeddb810582008359825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1790ea1acde5f91a717538a3c47309ae7520eab9c0f9dfec4dd701ad8cb01217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74fed689e426c84e774459a28ccb6827093cf69757c40a6281d73420db1ee79e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46b335ebb09824f2f2006cd2b0485c2e1588dd29664f13e2597578ef3b1b1d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29ad33ed21aede90b0e655461fa5b5858152ba7066f971e7d810711073dea21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a5acd4196cbf175d51d63e2e113da75971c977a43a859c338860343b0f34f43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3205fbcfbb5601d0e8e21cc6ecbe505b224edd5b5fcf362ac72080a88d43ed18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `640a14301fcaf2f94d59c8886c2973f4ddf15cc260e9706dfb302fc10d3b4048`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `532122198a18205588949172e6dad8f9f4ca3d26d75973cdf4e21a3cfa949115`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. The two pinned shifts construct a high-prefix mask across the limb boundary. The literal result at 64 rejects reversed limbs, 65 isolates the top low-word bit, and out-of-range signed lengths produce a negative-shift panic.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The two word shifts implement an MSB-first mask and panic for native invalid counts. At width 64, reversing the filled limb failed the control. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `7f181368cb132ca18243a3a8b1a4091b470dbac62c330d52e984f37b5b255823`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
