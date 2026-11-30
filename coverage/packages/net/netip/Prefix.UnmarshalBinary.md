# Independent review of `net/netip.Prefix.UnmarshalBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `0aede506d8a6828c3a60ad872f6923fb05d267003b463456d74bca24dc06e6f5`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aab3f3bca65da4d4c51dc923fc946f9e379497337c429ebbeaaf143daca2dc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1887aec624dfe98e112096ea430fb83142a32b95691adf820a399b530d609f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e842f9f62801959282c9307098a1458dba95fe54bd75ad003261e9a71f66d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b92a49bddd8f7d8d19695ca2c76e4a3b448bd0790317a3d71c39721b6c9f6f0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc1aa9e59e3d419fb6d3a929fd6b5ff15cb4980ee898816192acd1df2b82d369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f88a19a60758e2c9664f0dfd64bc6169693877fcfd4f1670052fb94b49003e1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `240c9f2549fd673162f9396b4d983abf8df8c41c406aeee086acd916ccf6452b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aa0bc4d7cf554ee237cd23b8ec4214adab816b904252cbbf960e173108e8469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ffa9bd5407d82ef000f1cc80dac338b8b227baf95a682bf62ffae96f40a24b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14f66f96f9c794078784c4dafa7cfaeb7b0b1eb414648bc34c2a6d8cf77c128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acee95dcd33e8c5bdde763e2da0cca2dbf52f6805bd32ae885e97fe6bb7456c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b23c619cd2d825cb11dba0c4401a45b8409c4d8f7be9d58251df13aeb9040468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a07e63bbfca2c5a1ce97cc37036e6279ecce9ca0355b5637ef69faa9d3fc997a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9a8458e60d008d9d541701c065631f8415bd749fad7c80661f787119b7e85a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65346a0c4e91740f61780c72bd82b5067cddee85691900a4e6ea3b8678587f29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `900eecb548e2a8b926efc354783d8fb85ea2dbdda29a07f96e75ea1c6c31299b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e4aa348afb03adb1861b40ba9ccfb1f399400a69f6cd140605cedf6967f8bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0d757b4b778c3c7e3ce9860b35def3cb4cfe6a28ddaa1a53314cb25f9f6d417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd84945a96ab5ee3626a734ccf98cf0a75ca787e651bc56e2a1774f8be80a64a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `217547c8177a1216878331ca66788d6e690141e0d3d33280936813d863486079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67e7925b091e3f2115e538e2f9ee8bca7e570bdcecc83d1f621f27c0baaa8524`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1995dd16f782aef054a4838d8ec1e1a828dac6f7ca5ddeed567b56055da04e8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05522bdc243c28c811d43321dfc2d7903b3926ea3f7ba9b6f7fdd56cce544d85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8412da3fdd67d257b80f4501298868a04474f84507bee953547458fe959cab8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc5b97cea51a162fa8567702ea56ecff2f9b3ea0cdd93aed2ccb30fab21f7abd`.

I checked evidence commit `b9ade71` against Go 1.27.0 `net/netip/netip.go`. After structural decoding, PrefixFrom strips the zone and accepts an initialized address whose width is invalid, with the exposed width minus one. The fixture distinguishes this case from a structural length error, which must preserve the old receiver.

I ran `go run ./difftest/net/netip/binary-codec` on darwin/arm64 and reproduced 2,502 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go, the native oracle, and compiled Lean. Three independent literal rows also passed each declaration with `go run ./difftest/net/netip/binary-codec/review`. They distinguish staged append writes, size and exact wire bytes, little-endian tails, zone ownership, invalid prefix widths, and atomic decode failures. The scope covers reachable address states, nonnil decode receivers, valid append geometry, and disjoint source and destination. Exact growth capacity and resource-dependent allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/binary-codec/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source constructs a Prefix from the decoded address and terminal byte only after the address succeeds. Rejecting an out-of-range length or updating after a bad address failed the control. The differential replay agreed on 2,502 fixed cases and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `a41a75f8bdfef47061a0a80075a171cfd4fac993d80d6f4055ce0412e782ae25`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
