# Independent review of `slices.medianCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Median.lean) · [Comparison](../../../difftest/slices/median/check.go)

Evidence SHA-256: `3d18decb0e40a9c3756f9e4eb6a334029afda9fa9f9ac341ebcc29c1184735a5`

## Independent review, 2026-11-28

The three comparator calls execute in order and a panic preserves completed counter increments. The control rejects omitting the third comparison and rolling back updates after a panic. The shared differential checks 17,497 boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `320c44630050cd151bc82c85e38dbe50e0eb66729a7bd4bdf00413088a647b24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a5abf3da7e5cfe6e94cf8af5081268e6f83222766d47709e631bfe498b5ab12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b794f9816c8a7eab83d2a233fbad319fb41e689c671158ccef64181842303665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3249ff272a69a21ded6f04d2a52c3d82ac62ddda5882fefe60de17b43093daca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0438150a67f7b9752d4cf9cc383dfda6d030cc82b935c9c7e25a6b014f671757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ea63122227269f973d0005c582a570d8e78e05e43b97b1e77eefa7186298c06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ebb532aa593ee8dbf4874f4dccb9bdef896bef8275d251bb05efd307a7b42bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec745a3b513582fad3eb93a77bad5ff7367040b0bcd89c76635dca741dc1a875`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2bad5a4088035e903596bddd92d73402ea2108a575173383babdf7f04f96b38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e22dadbee9b68cbd3b10e519454cadefca52582e8c70b9c5332dd1be00ecbc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51748a05d3bb25eba5e92e39806bfde164fdc6d227a53a1e38cb4b99fb009083`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68954fa1cf3994e144814649bbe277fb9b783171e2b8f560ffe5349e0afdecb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6856fed15a4011d37b4801769ca8f545ae34d8a495454cbac8d5092611cdc68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff68163b484d01259c053a3c53e5b9bf54ce0df2f08798b71e1df45719a879a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8afe4eb5e7e3d7a2c3ebc292b603270b3c559e14443bf4ea20095e426ff6e914`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42cafb29c8d6b6dd7cd7c9389da5d6bb9dc722bd95847be44cc02acc44b0a46c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c5d6d7429af58d721056ea80487e6320731ab969d0470c2d8f6acac902c5be5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52f58786916fd08e7945739ff3ae546225758198689fb3f6e77dc70d878c0568`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0803601ee253986b9fcd541684fd2b4f35961ec582194280ad5f3ea63002a61a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `105aa1eb733a6cea6637deb3fc8f21525f2d96c7a5121d622cedf2e1146a2f1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d8d0e4acef906917795d46d63d0007e895e0ab9b2490cb6bd54556a046cc03c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9573f9e3a386d3a57e15cc8bc071269d794d2ebc2e1f479a6ce214aafb8f7d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb6faa5a056caa77431a6ce26f1e4f98350255c82b8982c8304d0317af91af5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b792bec01a37d26f3e3c65187a6fd0255ba3282f7d3a2ca5c85ca7c84eec08d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9e05b63ab6c273cdbc2c6c7e9c3202ab4ef63eee3853bbcf9f00cf2767e4e4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a86c3cddb129b33ff994bea3d054e5cfddd9a9afeb2bb91c05b3f663f5730a94`.

I checked evidence commit `ad94719` against the Go 1.27.0 helper and its `order2` dependency. The returned indices from each pair feed the next pair, with the second index from the third pair returned. Each exchange updates the counter before the next call. A callback panic stops the sequence and preserves earlier increments. Each adjacent wrapper supplies the original center and its immediate neighbors. For legal indices the backing remains intact.

I ran `go run ./difftest/slices/median` on darwin/arm64 and reproduced 17,497 boundaries and 20,000 per seed 17, 2718, and 65537 against the pinned private Go overlay and compiled Lean. Five independent literal fixtures passed each declaration through `go run ./difftest/slices/median/review`. Two negative replies followed by a panic preserve counter 7 from initial 5. The callback trace `20,30;10,30;30,20` detects an omitted third comparison, and `20,30` at first dispatch detects forward operand order. The fixtures also distinguish general indices from the adjacent neighborhood and cover nil counters, ties and native counter wrap. [Independent control](../../../difftest/slices/median/review/main.go)

The native replay uses valid indices and neighborhoods on int64 slices with native 64-bit counters. Arbitrary comparator mutation, invalid indices, concurrency and native 32-bit execution are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
