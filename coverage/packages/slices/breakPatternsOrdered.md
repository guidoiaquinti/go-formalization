# Independent review of `slices.breakPatternsOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/BreakPatterns.lean) · [Comparison](../../../difftest/slices/break-patterns/check.go)

Evidence SHA-256: `f6d976f1afb7e623b3ed967cf34630d0c63c1baeca543ac093858e7cbfe3c4b4`

## Independent review, 2026-11-28

The pinned threshold bypasses ranges shorter than eight; larger ranges seed the xorshift state from length and perform swaps sequentially. The review rejects a changed threshold, using unsigned modulo for the target, and prechecking ranges in a way that loses prior writes. The comparator and ordered differential checks 14,822 boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `7ebe7675d64a3b7486ca9e47bf4a2b2f254159d91769e6bd5e3960b991309d49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ed5ab0add8f1d4b217782a445b583773d22d7cd1eb1edb8133be8a93e0165bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e61f07296dc14034f98bca1b51eb9fcfbd5c3e73498920836a598b7c6e381da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `875bccf9e8ca7c0998c414f065e0d998188eed898606b3d890626cfb0f84446e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22224ba9123fce5ccb0ae5c174795f2cb64a245180a94a9f0feeb001058197f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1b2c446d5eee516669bcdf674c9764f165a5e6e5a868523dd58f62352cf0349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bff9a764467ccc078170d7198c7cf29170c1bfb996090cedd6a015182fb0944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4db6ff41a4d3305a91f9ce1dba26b8589cf1d178662ca8576f788cea2cb39d34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddaacfb119662e720e7a215cba6189a1625d74474fef889a4864394f4de2d024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4043596bd44433a6c7c1faf56783dd89a8ee7519cc81c8993d010225ed2f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76f329b7b8d9759068e20d4233de6af1afde49d4852d76c09c94dc73b5550c0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `093e2d2184e5402ff86fcbb1766e60328309bf30a30a2d9066483bd19641e6d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7db94333ae93179a7e9a3cdac76fe6f2b8946e8c00f02f0f981b136ae05987c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfb90cd085311897b10548a7eec9fc8c0b1dc43361bc9172fcdd276ea3346bd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eab499857da724af2acf494b5d40c070ef43598c1729721acb85cfc3e0adf9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ba4bb33331c322edcc7fe6f55f23b9d26b16dfadb233f9f5c5c523381ce9eb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b3a978e29fcbe09d042eadb45ce428bafa6df13cd62806c6e482762f494c358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfe91975e9a7276177d538805a1d30b4d16b326ab5123e55a2a8c3dae3998c13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eab8f130bba239989cbde421da8816f2a869a09557148baba3040535d696d7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d34d69bb6b05e4356457154cb4436ef681e08f588509d1734d1d9f564630ab59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6687ec75ae552eb8d13ecaf8bf96f9f3490f7496d9bd99a70e4f8fe5da2e791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16112bfaf0cce27c4c4c7b70588350490bd2b1b17f3d856ea28ee3726224dfd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75213e4694e321ec0c092f63730dd14e31c2d5f6d70013307d3d6f54616eb04a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aa30039013ef90153f543fbb920728e399e1ac4ef9ea63239b6b6a6cca24759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5f378b133a5f3963d63fe7d6c28622f1a50934fc9e1ae0de019b11d60e83592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f7005e59b44b1e4a41a69dcac202c5e0d761573ea0473b5dbfa3e15b88fa642`.

I checked evidence commit `11886c1` against the pinned Go 1.27.0 helpers. The model skips ranges shorter than eight, seeds the same uint64 xorshift with the range size, narrows each generated value to native uint width, and selects an index using the next-power mask and one subtraction. On positive native lengths the mask fits in the signed index range. The three ascending swaps use the current backing throughout. The failing swap itself performs no stores, and later swaps are skipped. The comparator implementation never calls the comparator.

I ran `go run ./difftest/slices/break-patterns` on darwin/arm64 and reproduced 14,822 boundaries and 20,000 per seed 17, 2718, and 65537 against the pinned private Go overlay and compiled Lean. The independent `go run ./difftest/slices/break-patterns/review` added seven literal fixtures per declaration and detected three mutations. A strict greater-than-eight guard misses an observed length-eight permutation. Modulo at length nine produces `[0,1,5,3,6,7,4,2,8,9,10,11,12]` instead of `[0,1,5,7,4,2,6,3,8,9,10,11,12]` on this native profile. Atomic preflight loses the first completed swap on a panic at the second pair. The fixtures also cover spare backing, nil, empty, and a panic-on-call comparator. [Independent control](../../../difftest/slices/break-patterns/review/main.go)

The review covers valid backing geometry and the registered invalid ranges where intermediate signed arithmetic does not overflow. It classifies bounds panics without comparing exact index messages. Native 32-bit execution and concurrency are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
