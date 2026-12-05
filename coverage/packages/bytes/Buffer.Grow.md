# Independent review of `bytes.Buffer.Grow`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferGrow.lean) · [Comparison](../../../difftest/bytes/buffer-grow/check.go)

Evidence SHA-256: `5548ff0df0c14d0246624ae7cf5f844463673d2c97d1dd3714592e82a7d8085f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `797af6a75ec69fb3db1811789b557761a283f121511090420bd9bf5644d06cda`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `992bf632ca7e2facb9946efaff0759a974b299c0e4030b4405dc8ad24b78a7d1`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a19a8ed90a19451d30e9ffea98236f3d1ed25457f65ab192808c40230ea1b8cf`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0a014317153dff1231ec7077450f98833948a9cdfef81bfc843d013419e8791f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5234d38c3bdf717e8c5e84eea25ff5a499a740702f438d8f27fcbaee1dc0976b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7ed4fa149566fad1467a94929ff0f8aecf2c210ae44a47d2591fcab866508d6b`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `63e4251798b5a6f6194d1427847ca8ceea10afa3dc8508ba61ad31c819368d96`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0b0cda9c5ffaae486ed434bd720c3debc7038896ea282e6bea9753afe6c3126b`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `f71584ffe5669b92524525841888c6ba3f197cbf3fe421aa2466cbf38ad38cdf`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8eb25a353d360ed9b2d7a3db636d14c92f56b118b4048709c0c68fa55e736561`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `41b4d50cd0ae42fcd9dcbf89f4aa1315879aaa9857e1cb65911c7bb751ad6abf`.

I compared the evaluated model and check to the current scoped files and independently replayed 21,715 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed with the observations recorded below. Previous digest `83d93e096ccf778c744278fc86b71e9f92ee16aa34f4fc42f9ba9bc87cb658af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba5efb416ce79da344d9a8ce3181a25fb1217bbe232b4fd7df7aaab1238c1418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2642f2ab17f88a9a4900c71b4ee097b329dca49d9c54f6ea770a434ffd40266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ea90083d8514673b3f967ae3e8e5cfb83b81ca0b75e0a5daf240cbc41755109`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20326f66e710f4f2a645cf6dad38dc3b76d1a55cf3654c8ddde9ba3c7b185448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6108498e744b9e5f816f087f7824681655f93f111fd0aa1720f632931073ba46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7c13620d232ebd92badf0369327ac06b2a4ec9d1957e8ab0a44a2fa6397889d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccf294049b8420c93b90143037861c854eab9fba8ba7ffcb2e385c84ff879090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc675fb7a551fc0ec458562f7fbedd4fdda0a807568bef586ab5717740fa9e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c477cf094375be1d9e7bb86eba3250d2b8b3f6976ef313c17074987016b2d048`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aeba48434797ba1448af1877155784ccbfb0f82382d1b121e56bd0a3d40a81b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a83fba83eb436b270d430ca4601e98bd41850a6a585ae678558c51f63efe536d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a0bf9ae9544def93ed12dbd90077dd3f5fb1e5721a86c7edbca3124a026a42e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1608b17ab8d7561d852ecccc86bf7996ae285c21ff8348961d4997a097f13e3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d1fcc4811872428d064bb71f2500ce93ba5e1d1d7c41ded281cb116a1b1b7dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001fd74132343107ddb78e92ac173b72f4d1c502e22a69440c80fad92f260d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a1bd902b50ca2521677dd26594e20d1084f460dfb7daf5f1324600477fa3743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b413fe4655defa2157edfd1ab8b9234f6e779376b4b44896a4062d50d71ecffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f1fb066bf6e86d2ba6a2ac05b2bcc7fba62275cc0c2f9723029a86d0c9a6db0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec9402c95d6ca136ba2e04bc00bb2df5e7d173b3665a2ee385fd13b60e8ec362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4684f160d0884884b4c6e1a3c5a21ac96643c23f1c82828fecfd4b8d3a942fd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e257c423b774201ced613819c5c43110693e91270751949420c57fd0a8695fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `346f3f3a8524fda9809320abbdd3e1fee92e8c3bf51dbabbd9acf9e0408a49e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c2c90535a370eb8b961fb0fc2b89bb4046957c6b6abf28b4de2e58a79e2ca86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7f364f30d44cd56399747077cc91ffdf7905ec6d6819e9b7ca5ccc2d7b1b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86bf16c7896e2b0c9bf4e80b2c36c0f48dd8f4286ed4b016848ed120a2946a20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eaf9bfddb0712522c1872ef404ec0d65bc8f780bc5a4a6cb8cbe8e1fdc3b4a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac8cc199f15e9a74264478ac00cd46e9f28f9a91cb83b76def5f1cf976d0ac9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `393403c7a72bfa9aac2f7d1ec6f287117b2dba5be26977021675b1d3ea311287`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49c430b0bde866462fffff1048cc9317de7a2e5f82c8f2fe8ae48e81edf61034`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `592b06fa9ef4660043c4113c069c64ca0eaf5ae15c8c99b3aaada96f39c2e2d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92f72ad42dba6b244d3ae0f78d697b66fa0417206a02032efc0790fee3b1cea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bb23f1220774f833cf3fd1980e92346a9aa577e3596eec0a9ca48d4cfa84d75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05bd6066859a136ede9ef5797fede348b68c518b9dab74a9bc6735c431b820c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73047a5ad01086638d06edc6f7b76fafd70eb55e5ad65121dfd259979ba34e10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e5b8ec7e7e05b93f805afe9685ebbc420a7a780c01813b9fbba8fd0e22f8962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6b7f832f08bc248aa402e64c271d089dd8bf1b095508237480fb6dee39bca5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b75f8e29ef6d63c1c931f3697bce0d43654f15f0df08ca525d8dddd2636436c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03c276fd55cb94dcd69041196d325a6b02df01b83fb66b59958d7b335e8ca838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9885c2eeb3a6459b138e33fa703a0a98b1031bf0c8ccaf7fd4b2bd7964b78f62`.

I traced Go 1.27.0 `src/bytes/buffer.go` through `Grow`, `grow`, `tryGrowByReslice`, and `growSlice`. The negative-count check runs before receiver access. A fully consumed receiver resets before the first reslice attempt, including for count zero and for requests that later panic. The reslice and the final shortening preserve the original bytes. A move occurs only when unread length plus requested space is at most half capacity. Otherwise the explicit `ErrTooLarge` guard is equivalent to `2 * capacity + count > maxInt` over legal machine words. The successful allocation path reserves the larger of old stored length plus the count and twice the old capacity after the offset, then uses the pinned small-object size classes. Grow preserves the read flag unless the exhausted receiver resets. The native bridge tests the exact overflow sentinel and separate nil-receiver and negative-count panics, along with the state left after panic.

The author comparison passed 21,715 boundary and 60,000 seeded rows using 17, 2718 and 65537. Independent controls passed 11 public-native darwin/arm64 and 12 Lean fixtures. The fixtures exercised the two count/receiver panic priorities, spare fit, half-capacity threshold, length preservation, exhausted zero-count reset, and both post-reset and unchanged overflow state. A synthetic small maximum made the overflow equality and its successor observable without dangerous large allocations. Scratch mutations checked the exhausted reset, inclusive compaction threshold, retained read flag, and strict overflow guard.

The claim covers legal buffer geometry, small successful allocation requests through 512 bytes, and the explicit overflow guard. Resource-dependent allocation failure, larger successful allocation geometry, and native execution on other platforms remain outside this review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
