# Independent review of `slices.heapSortOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/LocalSorts.lean) · [Comparison](../../../difftest/slices/local-sorts/check.go)

Evidence SHA-256: `cdf76faf3bc79539cbb80cdfe80f915924aab13c90949b59c03edf13671bd34b`

## Independent review, 2026-11-28

The source builds a max heap then moves its root to the end of each shrinking interval. The shared control distinguishes omitting the drain swap, a step common to both implementations. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `7d4b8facee28ba0d9d0dda3e53ac697419996cf3cec31090d66cfdcb2d58d63f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98e67e5cc3e388092d2f8ac8f86d7c7778d3e8d470176548b67e11edc57ce72f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52bb6cd69746773ace48610c7e8869036c2a686bc723799fe9a7ef4149fecd79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3af357bd1ab38bfeb3452c610085d26f9015728877528d6431156e11d761ab71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b3309053e59f0611a580cce8a940768df28643b7f0c9465bda09704f70c2507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74fd96cecdbca042c2682a866acb9d093e19b47bfd74338d22eafe902ccc7ac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4686b2a807f8fbbeaf03d0b2e42e75d0b6bb70cc8a9534b77e4e530e086954a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32c65a9b7597daf8e8cdb0d4c01fec102c4ddea2cf73d3b2bc204fad46a9449d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16fa6dca2b94c46ef3a1d84ba20b92681922ba2207cd3afea419082cb852f2d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18d32a2f352e43b03d84f44d89987c9e672c1155472557ded75c9cf1df3d603d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `243679de49a831f9d776077044f353796e20fad58ac39aa1da5681b69d6f0079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae27b2ee99e26d323542659126537ac86f4b03cb755f2bfa19ce019669f12547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4077b51cc1fec423d258c36f9395bb2f10fa31b8e9428f12b5e429c55c9fbe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98d1388aba5ba4973eaad06117628adb1d764d7d2ecd69ed7ab8f1480a310904`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aabe31f814df80c9ab903809cb735f168febcd9568271b1ef05a96bb93459477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67b162fe136ad99118b1f2d18fb2678950f675d6a6e97226f41f6e1061f4ed33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf6d5e9ca1338fad6ebb4aff523408144dd0f77e2971738e8f4f50a061d33b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ed8e5b62eaf2c1da46ab95ed488c6605397e3bd2355a119c404f6c915b689b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6d17b8baccb6983fcd730a18a9a05c965a3e06ce1472ce73a5cd8ae6acaa4cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0316290b35fdaeacfb5b8f3b42693347045d9c3efd2a858e04110b16f2e5018c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca3307df66f53a011efb34ddfe41a30a795421480a3aedfa87aea72e35c37dce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f88485bc741eae7acae82ff5fe936795d04a467f25390da4cb6c9f5796200bf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cedc0d437926e21ae1e9b7adb9729ac73f76815536a755f33983b183f30a9862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6089bd0c62759e683327a7889bd2262b7980aa13a7118bf3862d4cd48257cd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ded67451337247a23fbc316e0effd5361c070feaee483a92ee36ae9613bdc18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `121a3d3bd3a6811abab5e042bb16f39716552288621e5774ecfaff8053b97188`.

I checked evidence commit `d508653` against the private Go 1.27.0 helpers and their Lean counterparts. Heap sort builds from the last parent toward zero, then exchanges the root with each descending endpoint before sifting the shortened heap. The independent panic after the first drain exchange preserves [91,3,1,4,92], exposing a missing or delayed exchange. Empty ranges make no comparator call. The source and model keep changes inside the given subrange. The model carries the typed panic and trace while suppressing all later comparisons and writes.

My `go run ./difftest/slices/local-sorts` replay passed 12,963 boundary rows across the three pairs and 20,000 sampled rows per pair for each seed 17, 2718 and 65537 against the pinned private Go overlay and compiled Lean. The independent `go run ./difftest/slices/local-sorts/review` passed six literal fixtures, two per pair, and checked insertion rollback, sift comparison order and heap drain exchange mutations. [Independent control](../../../difftest/slices/local-sorts/review/main.go)

The native observations cover valid int64 subranges and representable heap indices, plus comparator scripts that may return inconsistent results or panic. Callback mutation, invalid bounds, signed index overflow, concurrent access, and other generic instantiations are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
