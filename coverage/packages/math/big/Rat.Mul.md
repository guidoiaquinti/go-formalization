# Independent review of `math/big.Rat.Mul`

**Verdict: FAITHFUL**

Reviewed author tip `09487a4` against Go 1.27.0 `src/math/big/rat.go`. Uses the normalized multiplication path for separate operands and the square path for shared operands. The negative shared input yields a positive square.

Pinned Go, the independent Euclidean-reduction oracle and Lean matched 600 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal rows passed. Together they rejected nine mutations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-arithmetic/review` after building `godiff-big-rat-arithmetic`.

Scope covers canonical nonnil rationals, including uninitialized zero and receiver/operand aliasing. Native checks result pointer identity, distinct operands, denominator initialization and the preflight division-by-zero panic. Limb and allocator implementation details are abstracted.

Evidence SHA-256: `48710a14e56c74bd96a6f0047ee5033bc79f533fb51a78650fd16f1a8e33d829`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `46f3974cc763e8c249311497ab4253d03ab37eb5d4c50ce130fe884428851272`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e23d926533d2c2c0673143048887c9218e096d917abd0814c6d6dc9c127c488d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `14c2c432860eb20824903f27cd71df56adf0e988a0c0a47bf3771f89dee63b1d`.

I independently replayed 600 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `869cce8fc43dd503cbd7b8c186bec28937513b825cb4320f8af0f2cec21959c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06296f62461c793a772075d478f646aac1e69da3c1900d33161c74c1090dcc10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b09402c8f0496c70cec8b2e793e8fa93fe15dac622f1578956997d5323684221`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92573e3ac5cce89b6550082490bbc62b9a9d17b344335fced9147225ae50b2db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f68e7e78e694e839ae33dede5c8ee6f43949351ff0d8d92ab8eb367d71f3257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6886ac8d5aa69a8c5efe6051321d07272368751de5e1b6e7309b9f1ffcd53d80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c922aaf285dbe926415ea71f9925590492ecaeef3bf82edc8550dbd815deee8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a78226afc909e6a691029496b6bb8f41ecc17d3b833c055cd967005ec59b368`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e4c9f204f15180160ffbfa12e6b45b543f7da1f6fa33485fde1deb41d951082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb105e5ea38e4c1ff3a5f25134ffcb9c83c338cbdb0fd577a0d161db40fd1144`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c624fd77866a5ebbfd7320e088fc110cfb1303b39b4fe644c98ce523164d037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7255b26ad43cc6a5bdfb4b175ba843058c0be2f463f4a93f7a71d2bfd42ae57a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a42ff36910dd96a309ec45ab2766c41c9c2e0abb5a11a1453ca4be1ed5be00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee1e33b7617e570036f1e4d0d4aa3d6e799083ccc3c41bbf0cb89068f4eba334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0490cf788ab464673c7195744795dd68e58543e710391c1bc671511cd09acec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f92624cd26004b815e94d74f42ce838b811f9ad224904fb8e748205051dc5d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5231bae5481fe292d712e2eca7e90d35563f7a544a0d491a4c29fc74031fcae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c44747cac9bfc54d9b1d3c562e44f3a7e09c5ede6ece21b807e464ec480cc001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a4f85734d47b76ba7d2f68b2c2ea4e824bb29aff9688610021973c4a1828132`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb99759ed9cdf89f12f40a5e5875fcc9e3d8803b3816963bd2baddc9e4f7059b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da4ae265b2370f9803fbb115a16da26ffbfd7a1c3d73821f80505ff46fc8220b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea093f5ff47711c0e431044ecd7d8ec7e929f5e41040c514d67c26406d0ce5c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63aa28c5c358bc980f7a84e0c2bf52f48035c4dcd6d6ac669ec30f91aeb100b0`.
