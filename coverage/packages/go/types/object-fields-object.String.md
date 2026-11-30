# Independent review of `go/types.object.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `40b321ef40cdf2f4caaf2ccee1a20251bb1db248f26687dc2fb53d269ed0f8d2`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `7e24a51928db64aff1cfde50db45b9f3e596c375077011c8207ef20498b386a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d7e8218895c0799c3137c50ead4e73a8f944d1c659c5f4887671e6a33ddb782`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4b42b6a2b15a335de7f98d7489a2c89e02297102e970fc5f075798b43f4edb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d055a736e8dadd7bcd73288031ff43d0bd205c1157b7920c745e3d808bf9f64b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d17f2307d6668eadafa48f335929231cab39c51eda3e9f4da0360fa24f7891c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b676cc812a744068687960caacf2b4a56110db41fd9e52d0ba90053f803edc43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1336e1fdd146b9c8fa22a63c76599f4593c136a7754f24646781c23b4ea5fdaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccaea3b7d1adbd7166550b2d210ca8de12324c0415c145311c88b03ff9f8f057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b37a8bb43aa25e1ff9b6830434021c7a30b0d70dfd024d7fc6e3b7d8a95705e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90b032ab063b383952a59298ebbfa357ea1ff37d4ca61c08a2744b9c9d388a36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b363a689d5b5077e9d48f349b139cacadd462e2c02c24dc4292f4a732577ba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3374a9a7fab833a175faf3d220c439ea0f5a46f8ac7a68553cc26be4cfc14a6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3e513112c306224707384db9b315cce375a594979d49a6295166100b8bcb570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef1a6221e745820f8e5e57efa7c4f0a12be36a489806b7bc7c21037393ff234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22851a82129a3cf5eefd57262c934bb373ecc6859aed34de55d478e4953a02f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c164f1a328a1fae66437729720d68b7626f651a980a1b7e2b20079ce3a5fe492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca61b8c2f2b854fa29aa1c23b32092c622f6310df2264587e55875e1084f176a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ec02cc47deb462374f2e5c7066e28f294014c26c58cd667f87cb50a73d56ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad7c2d2ea8e5baf21413f585db20f10d9e555934b77bbe8f80e6e01a6b141171`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b54a4a3cc7928a699879206740bb344c1a17a58febaf62f360542c2558a835fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc1545a808c3c671e1c455e9977cac6beb2531af42e53fe0e2ce80d2ca6003f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e9fa2a139d55a8e720767d0f75d1595d0e6acc557892e712cea0e7f084e7e0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474fc8666f236b8df4e0353c6b08e9168289daa7d721a5f559c7063fee10e54f`.

Direct calls to the private receiver return the same abstract panic class for live and nil receivers. Native Go verifies the literal panic payload.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 4 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.
