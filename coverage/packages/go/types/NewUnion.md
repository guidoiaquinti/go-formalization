# Independent review of `go/types.NewUnion`

**Verdict: FAITHFUL**

Reviewed author commit `a8d07c9` against pinned Go 1.27.0. Empty input panics. Replacing an entry in the caller-owned slice is visible through the constructed union. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,100 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject fifteen incorrect observations across the ten declarations. The scope covers the registered term type identities and spellings, ordinary union receivers, and deterministic callback prefixes.

Run the [reviewer control](../../../../difftest/go/types/union-terms/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/union-terms/review`.
Evidence SHA-256: `2e4adf4cfc544838f946d0d336db09b04a67a40c6bb602026ffefbad8b4d7db8`

The current Go 1.27.0 darwin/arm64 replay passed 62,100 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed and rejected fifteen altered outcomes. Native checks cover constructor backing, identity, iterator restart and the exact nil sentinels in term formatting.

Previous fingerprint `49a0456162aff83b2cf29f83a0186220f2425f80e35c015ca3a9f0ff196678d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93d75cc84c7d3290a0d7d5658db7e4952838dbfff455a4dad659804d8fed9630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fa05960fc69b63e35ec782f9d5126a7c722179ceafdcc30a6fc75cf72a8b1aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05f52fa82bbb982468f9b9aa06f8a20a62e11d570d7373a727c91c54eb66aebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf6a1f9c4b14000fca7bcdec94ddad7843bf8df1501b88aef30a1c4eda2be18f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ef58b640395673e9ae430cde54e6bbec8b3bd34f8b4f3caacabaff167d11359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b44b4cb28a3ba191ac0b226507539cdfd6871a7ebfcf6bafaa2aa5b7a40867e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bc19c7c0b610e442434cb5699a1a6be581c2d37c5f6590a9c8e5f7d6df78efa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb0ba380897e43cd4848f30da06d18d4d38d48c3e1ebda2b55637ffa7fee5587`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec2e59e69af7053aad7a63514be54034b165511b1cb4880c419b9e23a06720e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10bf7c2dee76c247c998834509b0b31f85fc98994849c286c57c53e66241dea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6e91116a12be60d9f8eea1891ba81221082a8f4a6b16e602211332803fd76f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbb934c0a056583e8f45779a15d85db154a4ac5db28390ef24f83fd2485889da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba634e0d096b2349abb321d92196d67ff74725bd06580ee18a00c9124c0138c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ada1d9aa954ed629feaab0292c8293b47ad741b465421922873e8430d2a4e4ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `447e6f7cc7a1c5a0ef11a204001bd98991ff3cf87b2061834d92186f3f7cf461`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5effa2be4f9775e9c940109120316e0c14de08c1f163681957c8a286b7e3877f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a81f0c301db44795ace52af58215d2957558a2cc04fab5827baba97273c15c68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `255d25c3e8a8d6466e473f49abb65449767f9189b0fbb823ac94c5d756ffffcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d57450c507dd5eca6047ee5bd8039c2dfae2448a12a6cdbb9ab81e0cc026bbee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `004aba82b9e203bb3043a0bafb46377d519f03b342b1cbeebf705b09c1f6cc48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f33e3917433e581dcaa93bdaaee126a84e3ef59aac1c9573ae40d32341705a7`.
