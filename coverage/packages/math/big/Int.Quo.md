# Independent review of `math/big.Int.Quo`

**Verdict: FAITHFUL**

Reviewed author commit `2eb40ea` against Go 1.27.0 `src/math/big/int.go`. The quotient sign is the exclusive-or of operand signs for nonzero magnitude. Go truncates toward zero.

Pinned Go, Lean and the author bitwise long-division oracle matched 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. Seven additional literal cases matched in the standalone control, which detected substituting the Euclidean quotient in 3 cases. All six methods panicked with the exact diagnostic on division by zero, leaving operands and destinations unchanged. The zero-success mutation failed one fixture. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-division/review` after building `godiff-math-big-int-division`.

Scope covers normalized nonnil integers, the primary destination separate from or aliasing either operand, and distinct remainder destinations for paired calls. Pinned native comparison checks mutation and pointer identity, while Lean models values and the zero-divisor failure outcome.

Evidence SHA-256: `318cb3e12a6781f4b6104e18f0bdbe64fef2ac1ecd2e050a3620e67443ab10f0`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e1cc97458bc4e931128f574105ca5eef4cc0e7226c47ffd0f70a8915e5a4680a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `daf342c33b161e18a778d04a2843fe914adf144e97c90d42b5950b453ce61014`.

I independently replayed 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `b69b373ad0ef0cb8ff3eca5c1080fff0c03d34cf3e5f70c156196eebf7ed057a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b34ab828191b7f983f62de8944a5bfee4e890e0b46ae1d40c35fcb382a1de6f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a408d7595a16a8ccd45f67abf4c8af4cc425a1b0bbb40e4e98bac6b703994de9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33ec864a8fed15a41235d0d7b812f1a76ae9525c2d5452be15ee137d8874630e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `634d2ee6d96b1f5d17229993efd01158742bcbddc992b91129d325d1b3bc1674`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `481cd456a5def21eb1e4aacac02363147aebc18a8b7fc5175f7f32a8502ca4b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d20a8a26c1902bb202264a061aa865128c4b1a6f5ab7053789789d1a85ba480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fde8035d77152874e88534bba12d3eec46d01ba57949260aeeeb956e356b4a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ca10bf94478db117f79223a03a0d6e61cb58a0b82b83abba47fe191b8ccb9b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca00aaed9a73d77f210c805ab79f17e2b9f5a5f314dfac595cbc4cb2d7058dfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22a3c7bdf4862a629d99affe5d9acdb0760f9049931dad71cfd1e1b0af3969cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f0ec0a3b2377b2fb9b44fd4d26203c95598a0aa49edf2f6ed21aa07f2c91e3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7749ce73828391a37311dddb0cf32b0d79482ee6c0f30f76082f20e69efc6eaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53e38b8acf68f970611bd5dff767b2c801a74e113d76481e2891c9da359d3843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `495f0dbafe7389b6b530880d5d44ce19b3a8821f2bfe6048bbe470a8488cf410`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `647a7a366090039188533523b5b407d9a35bec66ae5c5aaa88ddbc864b6d2870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `730029b07c5937174138afb3c661df072e65afa64bdab3a277daf2aaa0cac14a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccfbdaf1fca14608416cab60a271d23f4cbcfc5323c957df9b399f6fb80eb7dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15d5b5aed0c7d8a492337ab0d312fd9e40c053eeed71ef8139c855b61c26f357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ae53f99d50b75211a6a76b03d8a4754a8b1372c78ee1e6cf1d3fd4972fd62e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be770d8dd86675e91e46c568c783250a5fda783d625ebab49f72b01cffbc0a7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32308ba2674542f3011ed74b6137fc49a80f1ef9820b4db74d6f0dddd8ddbc9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c73d22ce64e516f3dacad3bca3e75aa90c13e31683063872a23bbd5114255b63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9f611518db0d887c63a15892562def456902253cba0ffd5de47d013dfaac026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2c2edd0ce497e4ecfb0d1cbb6fdf41e31b8e905b3398d34da8537adc3add93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `244e5b17c7dbfcbc1b20fcd4e96dc3e9cac5ec5e104fe9e33a0ff4571059f528`.
