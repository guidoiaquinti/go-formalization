# Independent review of `math/big.Int.QuoRem`

**Verdict: FAITHFUL**

Reviewed author commit `2eb40ea` against Go 1.27.0 `src/math/big/int.go`. Writes truncated quotient and remainder to distinct destinations and returns both pointers. The model theorem reconstructs the dividend.

Pinned Go, Lean and the author bitwise long-division oracle matched 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. Seven additional literal cases matched in the standalone control, which detected forcing a nonnegative paired remainder in 3 cases. All six methods panicked with the exact diagnostic on division by zero, leaving operands and destinations unchanged. The zero-success mutation failed one fixture. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-division/review` after building `godiff-math-big-int-division`.

Scope covers normalized nonnil integers, the primary destination separate from or aliasing either operand, and distinct remainder destinations for paired calls. Pinned native comparison checks mutation and pointer identity, while Lean models values and the zero-divisor failure outcome.

Evidence SHA-256: `38eea22db1294eed57b97f4f632680d70f543128dc4be94230bc5f2d84329cbf`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6f88630118a7db5d7a3af2cb7edb4d5563f674fec1d082abfd072f037d12118f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cbcab42e5405a2c603d9426fa7465ac5e3f1d117165aa031d0d8b647a2b52d43`.

I independently replayed 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `2c03f9dfc99ae77d255c02f3ee11db8abeb85ede6e583740d881d3fc31ae5c40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fd478a9293fabbcf3b2aee1f5b7ed1010750a8d16a4928081ae4e89dcfbc907`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa6787d7aa90debf43e1db04bbc5677e50b68250b2f8b01a9831a513090f575e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d32c15ff516a66aa88c80a0823532a312ef71acb7f4a6a7831d0977c624f7e73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fcf62d672c87a01f2403a7ab2de44baa06cb76f2f7c04a1deaf556d3f5c8168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a28c605cc337ae985001cbcf740ab8c97f2c033d5230ef37ac46ef9541fc9ab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6935368f8d6b5b77a10ac1cad8645a381ce16869b46bc3286bf49a2007c84dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83523c5cc59e4c60c6ac1706c088835cb0fe2567b3d35c26aec6d7832de0ecd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32a0812c168caaef5bf071499caf4b366c0bd4ff401315946cd5cfd1f6a82f45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c8e88720e574f7e29802ce9eab7ceef98fc5d28c7c265275c2eed787fab9473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa082bc8ebec7d53004553ecb7efff22d17b9c24007c8abce02169308fb01eb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba3ce680be2d22be6d996bbabc2fa9577c8f6923b98c745259b353ebda2129b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef41bd851246c371c14b5eeeb320e5ec547506c993b815ab183704b6e075a92e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b0af1fb2a5bd4b2c3efa1abc51d6a2a85038d32d260e4becfb3b03fffb69a1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0705018388decd854ae412b146503a0b98b1b822978f372e1c7869674d3ff0c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `586b42a4e863603acaa4fe9cc0298f468aece55716bacebd9c95326e8e8d8aea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ea708b117e04533ff980e782911d416a897268474086c0222192841c1043336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661b38bd24add61a7ed8f2b923a1068c802fff193e17670a6a4ba11cee82169e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb61d6fc638ce90c580da64c3fd6025937d509b46524c685df91191ec279582a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7f1d38902274e97836cdb1afb905ecc254092fe8c5905a239835dda66e0e103`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5975bbb310f352e96960b2f012be8964876723ebaafa9000c995767009840ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e30257081f70ce78f03fb7a7ece7678c1d224307e1a7b2ea954a00dd9af6904d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a485c901fb7d83b7b7cca984667bfb58c017e77b349f51040737cad2c12e2cfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccccf9461a562864d60b2b80c152714d90532e7de24aac9b4d73300f85e74f9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3fdeff3e58f7cf4dccd0db21a67e481055fc9ea75496714758d11405e3652b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84d99f4b5ba5c9f37a3bf4665ea91dbd245c3ab0537484c189f98c5e168d34c0`.
