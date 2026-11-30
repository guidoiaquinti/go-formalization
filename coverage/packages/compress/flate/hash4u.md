# Independent review of `compress/flate.hash4u`

**Verdict: FAITHFUL**

Reviewed author commit `f161012` against pinned Go 1.27.0 `src/compress/flate/deflate.go:335–337`. The multiplication wraps at 32 bits before the shift. The subtraction for the shift wraps in uint8, so a requested width above 32 yields zero.

Ten independent literal fixtures passed against the pinned native entry and compiled Lean. Saturating the underflow instead changed four fixtures. The runnable reviewer program checks the exact rejection counts. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/hash-words/review` from the repository root.

Author evidence passed 66,240 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Scope is the typed integer operations. Hash-chain and compressor effects remain outside scope.
Evidence SHA-256: `2faae3952cc0b9be460e0f6bcd54f82e89aec9612b79e075b9e8ca28f69e7c73`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d84c8d9beb513d9fe3e21ef66d0d7eb5e4b25de74523f46aedc363584a298151`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1ed62850faca0e8eac8cdf09094886928558751e817faaf4dea06814f51db55f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6fdfac6932fcb29ddf8106f5554eff38b7760d305e1861606736ce0f6de8a7d0`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1004a09686c42c44f029c5c4cf4e16500eeb5f8bb432b33a391ed90c54fd2e29`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c50f704e0f538b292425423cd85a515fc221f1d0d4162eb747c3c6f52a69621f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3f773f5d656cea1d9911b262f703a9479af193cd0aa42ea747ffb98a920fc775`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d0cf51abf85f73b2b9d546c197d904479bf2c736d8a657cf2e9bcdf63d717a31`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8df476a910149f241ffcebe792fc9e309f462b5e144c20abd77162ff18ab91a5`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `bda7cb6dd20c37d5537fbbb016e28c0c3346d7df16d2d47487e2dc3736947256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c394852a2ac0b0dc49033309298048e8be225eeed68b964d6567451215a1c86a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f9f4ba268784faf22cdbf7a69590370e092df99c983c63c3bec462e2bebc239`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80ab11704d68f821ee16cf0271686bea8dce657c9afdcb8e9444076c9c70b87d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04eab5fe32cb16f1e4c263aa7a65ed93094b988581f9a352e400df31d335f11d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09d11302573eae56eb7227317b960c8bdd3fa0a07d19360573040f9e619a3ead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96d077a6f0a17d218618a92a36021d10742f7d2e75d6d7691618f11d95a59ca3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4cd8b071283a976fd32dff3484013b19f42cad38d2123b6cec6b252221f11b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1244f127b6f6fe0b7d00af177b3088bf85ceb6eccf5ea36f5c803d1974670bc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b20ff82b5732edec3cebb6836d947df0edcb0da27810f7134e0347a25dade6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9081c516cdc027d806b11cdeda925b18ac521695e653003a5cfe597a3bfb34f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5b7cea67c45df74c16a1c770f38e56b6c29398fb5dc8c4fa969609bf7472b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1667055ebb34d9d22fc0ad3d02e07f10db1ec56e4c4708491fff36218ef25f23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c275da5bed95dccf68a160b60a301f8d46172b08dcc550dd0501909109cd2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbdb045a8c24bbd1319571f102f2eff6d2593787f743c8d8c1a020e87bc3b941`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `807a319f5cfea21108c71a49bba6a048e6950a659c6d34600f40a18df9a569cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72abb1bc70d8d3e0063a17bdddfa180c7e55c7edcbb361333188122653e569fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `384103256202a894256f490286ac9c39819883be4c6a2ea73145d52b990b9b51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b192b0b87b61d23953b3c4ef353c2a79bb1df06f4f94c300b5908375a7dbaa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `214a134cf78bb194dbf58fc32550bef90f7770858bfb3e11490c93cf96b5337f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da8c756512c2b8fce9885ffa4a19868592c57f20bc753e0f89b5a89344fcc876`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `762c90b2d2ac0839cad85b29b5cbe9a80796ef0a30149cdb709968dfedfa0dd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9394982c4311cdec53e948f5d3e8e00411c0bf8a880384d00965d37f82b3f4a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb19aef1b255d58997e25565bc64b372f4fcda45f3216afa5053294286750726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e669fc0d8cb2d7d39b40e57fc4baaf0d27cc7e8f9a9a6c3e8fd41ad2f747d3fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c4b63bf0f20967da5d9b4d724d43b3c1628c3ddcf8fa6440f5bb1725b9db3ce`.
