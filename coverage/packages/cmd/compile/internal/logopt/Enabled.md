# Independent review of `cmd/compile/internal/logopt.Enabled`

**Verdict: FAITHFUL**

Reviewed author commit `802f1d9` against pinned Go 1.27.0. The literal fixtures distinguish disabled, enabled and the pinned panic at a different byte value. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject ten incorrect observations. The native source positions use two known files with no inlining.

Run the [reviewer control](../../../../../../difftest/cmd/compile/logopt-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/logopt-metadata/review`.
Evidence SHA-256: `3852a6f4b2cd04fec94764e113ca7e3ef44a38546f95e0262f8aff9a767a9451`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `89f75a69283e0ff9dabd362e7d8b84bfb7f07a320862a81a43bd65092416dc24`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7f8865efbe78e4f3deb45ac302e0cdb316944ea1bd93942235a0667d34e9f1df`.

I independently replayed 4,096 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `036238606b33f4350e9d440f20432e6cb216b7bb2effed48b28fb90555bd2368`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31b097c9d0f38b7fcdb2e665448274eecf616f8400187a9c3165b663fe83d09b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cde09aac6e90adb912e5cf4f11269df36ff838602c8e7eea1e3ff3eed9ee2be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caad146e522dbda2ddb99bea29acd3fcccb87374d20641974806d9111ab35073`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c3e33042f1763fea58f3096156e4a5aa77a7c15415828dc09dddfa7f164ad57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d436a24b77621d0a474daf4b1b5e8da114eaf9eb918cd06e7a231b1677e31f2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c52d7560dc910d514f45d7d034df858d5bbdab0e0c3c9d20cebd444db3c453e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63101c8b395ef52c4784d704324957dc5c1707dc67eb0fa21bbdb3f9a06c6705`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48acdd184d8fe2e4d8ab7781ce87c0cff70390d7388a1cf2e471433aaebd9b11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b8b15342d760f0dcfd606df772a096550fc015fc99b42977a4b56a7a080fd49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d045ec365167c88030f1abeab82b417b21b0176e112db8d4f6100221c95ad7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f79ec3877bd743808390da57b78c76b9d62c27c53daacf676b1470b96bb0c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0126c099b0a22f794b410dc6a416472eeb50438280fc0de4b735cf4bc411f19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `254025ed5b1ef3046d63c72443e277983a10968e5427caacc31e9f538c673655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b44070c79a3f32e05d0c741186b11a82d81b78938fe11ee2f940f9217399b04e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f1709034198ba994b586478adbd4bc586fd019cfca86339e7b5764bc86478e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a1891f1e54e69b241dc43eab218fd1cf86a3256134866c95e9faa1af1748e1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b8b9ff00a5c4c106081035cc514f088db22f4fe8b696937144e836bcdcdf7eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0acd3fdeefd61f4bc7183f8666cf686886448d3da586213bf4c8581c07e9a9ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c6c2555fdc38b7bd7b3604b38b9428c90b431e12c972d998edf5228c756c812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bd7f63c098a0781cc6dce47fd161635f3f65d9da04d3e239221c84ceaec31d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eca2383758056788f9090f454b6f83017d0d10c66bc3bd5e4a8448d21e3255f`.
