# Independent review of `slices.swapRangeOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/SwapRange.lean) · [Comparison](../../../difftest/slices/swap-range/check.go)

Evidence SHA-256: `346785a493112b7793f814a4c20c14c03e0637347fe77d69e25d5de24f5df413`

## Independent review, 2026-11-28

The source performs swaps in increasing offset order, with ordinary bounds failures leaving completed swaps in backing. The control rejects reverse traversal, early prevalidation and capacity-based access. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `81852fe2e62e54c1e797cf96b6f10b117eb164b3e04e0d1bdbd3dd3b51cc52a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `347627fbc41af3df3de297a9211e60e945feaea1b5ee1fed4d2a868c9b265563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baf2692634295efcdf5aa2ff0fad2f935e20cceb05cfa1da0708362df85887cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0a9f70be7b66c5f1feb948527afd0c57f3babb3d08f11324ac79c867267fbc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ae7ab8dd717eae7a0a4dd98af77fce275a684db0656b2db6621792be1291cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52dfb3bd858d7e062fc369543f7c61526d7142ab647fa4f4381aa9c7b822f112`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa16d3e5b16f8914ce817113990ae7155d586350fae08336e7394bf8760cb5c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b77ee37d79ca7d4070ba09363a0f1285ed3675a292e7c4d840dfa4bd2a3d22bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `383d65cebc458b931db8fad8f17d80a14272fc054f8299caf6a5d1064dd9486f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aec3831991328527b076c83f7b50e6fe57782d8edeee3e113bb8db7d38f31d21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bdf92a51713d54c8a904debc3993c718bec4de8d08669c65abca82720df1a1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36f74de3c8c34458e24bb8bc84354981c15153c56c1de77be80bf8c0101b65d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aea9169c4047e6b05a53a318f33bce7d6b1cdd2b033e84a24cce2de95885e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce945474841fdaa97d9055d42de58b8a7bd097f6f200e0740e8fdefdec393f93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a8346b8e334354faf4bab2a00ec9acca7c19f38a51fb991bcf167db12854378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d246ca7cf8ad5f980ee766907ab610e92cba7d96b5df44ec27e944884e89c83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c40b11ef9938ad5e6065777bb39244c30c2dcd0ee1a273d7735e4d7e694cdf62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8891e820d79bc77e88c0cc02bb9e993c9e609523b0a215f04c90a1dbf13357fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c0789b27920c4a71081827760bfabd206b466114027467b540894a67b1aefdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa5f4d2d802ce160ed19a94cda8e587c08bc916992ef8281f0b93191ba5fa754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d490fa1b3315041bb24600ca0c8ca1c7908653b6ee9dcad811b6dca16484b9b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9613882a4f26a1ee6ca4bd9d9b5dffb86f2a878bbcfcf388dfed12edbb825b01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6402b3f378884514f9596a19a5c1d2d901b65ad1b0f6c82b66ef18ca1986561b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d995ee599a73cefc34559aaf65819494eb7ba11a9d3c07855654ce8f58bfd3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6178976db6caac998406ecda009a882267bca8bd0733c1cab26a4038f77e013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3bb1da98f0cc952ed5c679e69e73afb899a790f0e50ed6e99e1fd3ee81e6f3d`.

I checked evidence commit `70bc0e3` against the pinned Go 1.27.0 private implementation. Each loop iteration reads the two current cells and swaps them, so the model correctly composes swaps in ascending order even with overlap. Both accesses are evaluated before the stores. If an access faults, all prior swaps survive and the failing pair leaves the backing as it was after those prior swaps. Valid indices start in the interval from zero through length minus one and advance to the first out-of-bounds index before signed addition can overflow. A valid native slice can therefore run at most its visible length in successful swaps. Nonpositive counts skip the loop entirely, and the comparator variant never calls its comparator.

I ran `go run ./difftest/slices/swap-range` and independently reproduced 4,855 boundary cases and 20,000 per seed 17, 2718, and 65537 against the same-package pinned native Go overlay and the compiled Lean model. I also ran `go run ./difftest/slices/swap-range/review`, adding eight literal fixtures with both engines. On backing `[4,7,1,8,91]`, overlapping forward swaps produce `[7,1,8,4,91]`; the checked descending-order mutation produces `[8,4,7,1,91]`. With a visible length of four and offsets zero and two, the third pair faults after producing `[1,8,4,7,91]`. The preflight mutation rejects before changing anything, and the capacity-for-length mutation changes the spare cell to produce `[1,8,91,7,4]`. Nil, empty, identical locations, signed extrema, and panic-on-call comparators were also checked. [Independent control](../../../difftest/slices/swap-range/review/main.go)

The scope covers sequential access with legal slice geometry, signed native offsets and count, and index-bounds panic classification. The native overlay instantiates the generic declarations with `int` on darwin/arm64. Exact runtime error text and concurrent access are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
