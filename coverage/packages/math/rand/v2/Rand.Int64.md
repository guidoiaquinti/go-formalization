# Independent review of `math/rand/v2.Rand.Int64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../../difftest/math/rand/v2/word/check.go)

Evidence SHA-256: `6d40daae1b6b7a8a8dacc934f381a768cf87aa8e3bd475b38c42c2df897096ea`

## Independent review, 2026-11-28

Go clears bit 63 of one source word before returning int64. Lean proves the same low-63-bit interval and the overlay checks panic and draw count. Keeping the sign bit fails two controls. The comparison covers 1,536 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `77364f9d767076276452b4aa98837dcd5494e5a26be5d0dc4a9e7c324eceb218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `791f4d2b4221bc6d82c42e458ebe68bb6fb1772b2b13744df3f89dba634b9e94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45e5c74879eae0502969cb26ceae198c8cebf47139a36e3ac32f5ad2d1dc792b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `037baefb6ce3f5469f1a288cd96bc4aad1e65d7118a25cb67ad1d0bb94431e3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d64b295ecdaa8054074867495d41d2b66e409b662dc78b049ad9a743399d6329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f847e429fb2a3ce89bab4ca694685dd29bb2cf8b1252b345bd4c2297305e945a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85b96fc32c320ec46e2a0aa54db2db73192cb0718e4ffb069f43c05c5a0f586c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c41d6cc84b083abff4e5ed6bf70f392e3b5bc4076df2f2d7b3095cb7f07c114`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18d093ce0928ccb267ffc0b17104204b837497218fb87374e9fd6a50567a2417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0e952e98b3a378f4ffff398307743dd8d7ef265f0e1676fc74cb2464188c3c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50cfcd74a61328dbee01d8609fdd0638ac1a79f9d823d827124a5095bb6dcdc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2d43170c9920c01000575a83cb7a6a2658ab2114759d6a55fd9b437226b8ffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfbccd0a30a09810713efe72543cf8533b91b21d7742809a5ff884ab086b80a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `734d0bbccc6b21b69a2806f7de3acabc79a92c57a4ea0f4704877c1e5b775431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bea54249787a62c84cb3ee0efc2e2fded73e57093793234072d57f7a07cd5f6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dcb4df56197a867e1833d39f8ffed97826a2044dbccb442f13a3002892221fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59cdffe5b5a99c8a920932e4351e719317fd99493e7331e7755ba64f8fc11313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de210f388ba6f1ba2fda92b721ee3cb1678631cd7f9adc3f8b879bbdaf2b923a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5a503df630245976e81bbc4afb5690af94d3d23f91b10f8465b34b7cef90213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5783b6c24ffdc95df4a35803a0a1f577270bcdcb6cd75261f77af13a039891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bffd65044a681ee49e6e39020efedcd7364daf066e3f3f3897090f040e5ad025`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00e6ca9889a8d62e36bf9831071720c20316cc5cb6fc59a4e3fa8fd33375b862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5676bb7693093d3869c842c605ac86c9b12d60fe5548b9a026156a531b67352a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ea80ca2542b0e56dd83944fda631599b1d1a66c51fd109f415fdea9a90badf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8aa4cffb8c3f2d296dc3c26cf614674e9428f8d12514aab46bd38dd6c0feaef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbcfe90ca7ee9a14926e06e87c9ce268cf0e2eed1c33eced3dfe3c74efec9501`.

One draw retains bits 0 through 62 and discards the sign bit. The native controls verified the identical source panic object after exactly one pull and nil dereference without a pull for nil source and receiver. All 61,536 author cases and 69 independent native and Lean cases passed. The author seeds were 17, 2718 and 65537. The reviewer control includes zero, all ones, and all 64 one-hot words. [Model](../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../difftest/math/rand/v2/word/check.go)

Native 32-bit execution and arbitrary callback effects are outside the review scope. [Reviewer control](../../../../difftest/math/rand/v2/word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
