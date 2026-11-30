# Independent review of `net/netip.Addr.appendTo4In6`

**Verdict: FAITHFUL**

Evidence SHA-256: `76366502a064f881306e89d63f90ed9975aa2125e97dfdaabefcf503a4b652f2`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba97bae60059de797f09953a3af6004d02ae0dc0063c7bd7a8002250c944b843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `957ebf3aea0cc928b589d76f583954abb9e3214acef04f731ac43858bad203e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46e3d03f1c23ea549c2c98ae1022526663e5680eec2c4d5bcc4cbef0e4cd2980`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b361a8371e66a73fa03ef9f6042bb4a60831feebd4029d0fa30dac420751b359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6590f96e929664d7cabcab3df68cdc8326762f54b33d4604cb6c39a217a3cb7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebc83c64839e5a7b471f2d704769da824db3fb75b8e69f98528e4500e58a13a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82f3be16a7167af1742e98e81fa4fc9ee656ff9ce28e54d51ed1ead7c3701caf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23d5f789b3d331d5980ba3601d1c3e9e83f454de11c16732ae537c29948111f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17222a395fee2945d319ee8203879dd1de045647809332bd8c5ad4b453e30b1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b6d237d27386a5e463a09c533e2fd0f5a7a019407c40838ae8edfe15aaeada9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bfde5098da28f73b342cd214c67aa4a49fd1435cfe4bb2e63db51b6c5d42a95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da5a37e07b2e79fd19203e0ba3b13d9fe0c572ec88607b846499f72b390f3dc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `643f6a856f37015b52280c3d4bd8bceb1ec7a601083257543d2d5b73c574dc3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3fbfc41a9f67ea2f35e53b8b5d50126939845654249698a2eeff207309f9d0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c837465e684251c60b1e0d18e9c55899410aa522f16ce8c940c398ecc4c1d83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a04e7166d235ab80379aee56959c1604e368344016fead0d58bbcb1cdff73883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e5d8391ed31a81dd1df7fb35410e3fca4342b19261e0ff5b74c4fc28578805f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aafbad6f8aa2f571b3b94599b16947f8e9ed743d65d5502e4eb4f196c95a4e7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cdbbba9c8bc0a754437ae971fbdb9084e7eee649a2d6611aba34419c1f938b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab9097533aad9c2cffe234eee1ab4bf460ecf615190929ee716d7da654ac691d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73be31bacb409c2ce7d17331e7d0e6877311102339f5c500361e1a0335a54668`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b1992cb8d7c2ca8aabeecd6f1d7d4adfcce9baa55d06c8553ce9ce34890ab7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82351bc015b93d3c596ed4f6839cdbd9556cbeab87bc89ecbe37570b3564a32b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81bc2f60404d4bacb80e2147d254d9a1726fc962cd9395928ecd2231229b5248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5804629a2555d5a012039675e69b945ad85344e1c6dbc8899b3f698d0e859fea`.

I reviewed evidence commit `f91be9c` against pinned Go 1.27.0 `net/netip/netip.go`. The source appends the seven-byte mapped marker as a single operation. The pinned private call with six spare bytes keeps the old backing store untouched and preserves a malformed byte in the zone.

The direct comparison on darwin/arm64 checked 3,584 fixed and 60,000 sampled observations on the declared address family using seeds 17, 2718 and 65537. The independent control checks four literal rows against pinned Go and compiled Lean and rejects six deliberately incorrect observations. Scope covers reachable addresses and feasible append buffers. Exact growth capacity and allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/addr-text/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source appends the mapped marker as a single span before the IPv4 text and raw zone. Splitting the marker changed original backing bytes in the control. The differential replay agreed on 3,584 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `8d4de3231faee9a747dfea20822ad9800808ea38f3adc39a6dfa008f50183cf5`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
