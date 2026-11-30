# Independent review of `math/big.Int.Rem`

**Verdict: FAITHFUL**

Reviewed author commit `2eb40ea` against Go 1.27.0 `src/math/big/int.go`. The nonzero truncated remainder follows the dividend sign, independent of divisor sign.

Pinned Go, Lean and the author bitwise long-division oracle matched 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. Seven additional literal cases matched in the standalone control, which detected forcing a nonnegative remainder in 3 cases. All six methods panicked with the exact diagnostic on division by zero, leaving operands and destinations unchanged. The zero-success mutation failed one fixture. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-division/review` after building `godiff-math-big-int-division`.

Scope covers normalized nonnil integers, the primary destination separate from or aliasing either operand, and distinct remainder destinations for paired calls. Pinned native comparison checks mutation and pointer identity, while Lean models values and the zero-divisor failure outcome.

Evidence SHA-256: `d04a36520b29232e550957ba01bf51dc620b482c433cbd0fa25b7dff6c7add3d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fcdf7d3f489e178e2a0a45aff5a470a10d374c4a71bcd61feb893db6733a5b04`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0fd1ea8bde6ec5abff7fe94e192a44c946de8f2b8f6dded6cc8d7bb355cb615a`.

I independently replayed 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `92e3bd5cf036ab446bd9d27dc803bdf416daa2c30019bfbd80f64ca4c6235e5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e21c12d4b13749284027e0fcab3749b17412e9accf2abe348d144b2b3effca28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `723ac8a89c7cacd0f6755ff69144c6927b29683fc6d820681d04323586ca0a04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cce6ab409bebb7b4fb214d1b9f3832da4229fd5bf5edde420a6f29c9ff9bd168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7268329674a9f25bd2981515283c64b35a622dbe823d889394a0e5a7830943c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `737527005463d17f7b50e9aac9e29b08e8a989a62a8eb471f5167a5bf45563de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f250eacdca2625c082d4a6ada2bf56b7bb69106f303f0ec3cde196c691987ef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d24031850e0072013d1d1b6322ac16846b6b2d0300aac0bdd664ef647f98836b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12e580fca235b15266da68b24e79060ea0f072d53c1143b0c34c7bb13e049ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a73edfd6b472d0b6da130b5733e686f2ff845abc60a9b43cc5e5c1607f6b3cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `768dfa9a303654877ecf3702de4def04ad8d68f6265c88a48efacfed6954d4ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e783412923e7c7e9c2f41d62afcc85ecb32fae7177dcb36609a1585f4a691ae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b00cf83935865896d0464e625584e46f7a7f7935c9a82a513c2c8b45841e0e83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `810718fcf60ccde253bf0d2a6ba3cc2727fde5b5b8fb2d62839f5ae2c4f9abbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba17f9eea2442d925507ec9cf484d7fdc76f57d4225cf4a20d5ba4da6c7631c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54bbd32aaee8f2c7e4824db03c46345cb345e28124d87f9e5913920a03bd0ff2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17e20fc2f9a347c022c45544c348ce3c7dd781963fc7958550dfc827420e485a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `350e867e4cb30938b56693286b399611419b1092f81e9c4c1d3359f6468ac52c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b611b3aa3b3e79d208aea11dd4c4f7ef00f259f61c5db46b1d12d1cf7dc271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `164f573740d386ee82b76e7a8382814f9411b663c44e90b3c97a0e7ede048a79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27b2a22e6f597a7d4827a9296999af3bef24b344e32004c101ba508521160967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5552e4c38afff817994a3c9c92b745b82780f364c2959c4c8ad1e3390fe2ed3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4aaaa8f8934e077a1c3dab2b767ddce5480014c1524bc5657e1e978b99799e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `634a83694c2d2c9812f704f62dd666d5f6a40c701682e5fe4690d95e9898f9c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a8521986cc9d4a83a156d4c05ef95131bcbbfc5b7e2217d3205540b8d793e3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `662048bdcb28dc47e1e5b6525eb5c03d7da1c358157f3c6ec392fdf094c909fc`.
