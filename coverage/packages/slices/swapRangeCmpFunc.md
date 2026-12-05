# Independent review of `slices.swapRangeCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/SwapRange.lean) · [Comparison](../../../difftest/slices/swap-range/check.go)

Evidence SHA-256: `8a1fc135113fa3fa532f45a2ddf97ba8ca8aa168a938a66701a411ee78938ef2`

## Independent review, 2026-11-28

The comparator variant uses the same forward swap loop with no comparator call. The comparison uses callbacks that would fail if called, and the shared control rejects reverse traversal, prevalidation and capacity-based access. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `7694521b260289fe7524eb40e06718e8a11bf36bb5c4d7a7de23d8a6a1066a16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d9214e068cfb04a0c98289a3b03b5080bcbc57a3dd7d908288628e9775dd17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7056bf695e21714fb8a3d4f55a54b138bdab5463840c0ccacdbb2f291f7de2c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5665f43a1503500c1117473c2c179cb0fa07e7b630fcdf226d5a9ccc147b4ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a55d8a0f5a51807c3c4bd25554fafb02076089588cb6ada90a78ba0bf016565f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23df260fc7c63f38a10e6223fa5774e81297f991675995c07868407f5dddbef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a64b608ac2d9dd929af546002a50159b77819d219ae7560dd8b8a5b6d1caebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d6f38566f719db5ac90459ed9ed4ded6fc7d61da0eb30ff9c5322291c888922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4a5b649452fab529ea43f43935ed626c408a7103b39f568b1f37aa17019e1f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fb3be323fd8179833ffb24f19cca970a4e266f9985d256aaa27b8b307e077c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8014e1141a77f2f780e7aeea30761192c217cceb583e117bf18b2dc128ed0320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `144ff4e17e7e6ab2c62567a8b0dd805481a6864a8b9c21a24785caec574199aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17723a07331c48c25a929d42caa1a3f03388cfdfb021fcba1d601493cfa90fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e20caac1c2bfb39c3d35779fd5281dd18f2f093785b4210fafb62f3189a68602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec4dfda09b5146b3f27cc41f18104521289e8a0fc5f456d18190b77b032a545`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ab60e3c7ac7ba0a958aea3ec3c60d02faee0b90dace1ba3be3a5cc494265f98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2243604f9a134c97cd14c5109265720a0e736aa92107b82dca5a3c3c127604d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fd5293b2f337e336ca29060c314c1ea3515cd42d08b3bc101ad573fee719653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0251cc379b1ac0044353bb427149bc70fbe0ceff1426669ab327e9174892227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d0d5fb3a24c030692a2d64ce971b6467bea9900907ad8a7127c28b20489e351`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2294f8a9019aee6017786c299824140a169ca8d6d07e760cf880031fb00d7f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f2f58d771847493f0dd544f436bbf38169fa5fcd98d25009e2285289bdf0f29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e1743e912f369e3b2fcff9a4777da8378c3f10accd0357fcd944582b5a7feff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18460b8790b91b5bde3eeeaeed2b78eb8a7e189d1fb2f4645dec2a495577f2cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c50612d4ec82e5e96988b2b31160fecba02cc4d1a66b56fe70c27c632e5ad318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42e35b141fb27a5354da29b79df667a652f35e122a4966f6b1415a36a4831f60`.

I checked evidence commit `70bc0e3` against the pinned Go 1.27.0 private implementation. Each loop iteration reads the two current cells and swaps them, so the model correctly composes swaps in ascending order even with overlap. Both accesses are evaluated before the stores. If an access faults, all prior swaps survive and the failing pair leaves the backing as it was after those prior swaps. Valid indices start in the interval from zero through length minus one and advance to the first out-of-bounds index before signed addition can overflow. A valid native slice can therefore run at most its visible length in successful swaps. Nonpositive counts skip the loop entirely, and the comparator variant never calls its comparator.

I ran `go run ./difftest/slices/swap-range` and independently reproduced 4,855 boundary cases and 20,000 per seed 17, 2718, and 65537 against the same-package pinned native Go overlay and the compiled Lean model. I also ran `go run ./difftest/slices/swap-range/review`, adding eight literal fixtures with both engines. On backing `[4,7,1,8,91]`, overlapping forward swaps produce `[7,1,8,4,91]`; the checked descending-order mutation produces `[8,4,7,1,91]`. With a visible length of four and offsets zero and two, the third pair faults after producing `[1,8,4,7,91]`. The preflight mutation rejects before changing anything, and the capacity-for-length mutation changes the spare cell to produce `[1,8,91,7,4]`. Nil, empty, identical locations, signed extrema, and panic-on-call comparators were also checked. [Independent control](../../../difftest/slices/swap-range/review/main.go)

The scope covers sequential access with legal slice geometry, signed native offsets and count, and index-bounds panic classification. The native overlay instantiates the generic declarations with `int` on darwin/arm64. Exact runtime error text and concurrent access are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
