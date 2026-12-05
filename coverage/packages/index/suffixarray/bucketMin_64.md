# Independent review of `index/suffixarray.bucketMin_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the per-cell prefix sum and preserves untouched cells, including partial output on a bounds failure. Interchanging inclusive and exclusive sums failed the shared prefix theorem.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned same-package private Go overlay. An independent histogram and unsigned cumulative oracle checks full backing, partial panic writes, selected capacity and frequency output alias. 2,908 boundaries and 60,000 samples per declaration at 17, 2718 and 65537.

Valid slice geometry and finite feasible arrays. The frequency and bucket slices are disjoint when frequency is nonnil. Nil frequency uses the bucket itself. Includes cached values, short views, invalid integer symbols, signed counter wrap, and the bounds panic class. Arbitrary overlapping nonnil inputs and concurrent writes are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Buckets.lean) · [Comparison](../../../../difftest/index/suffixarray/buckets/check.go)

Evidence SHA-256: `397270e5ad3a07cad56a3592e7cfc826e8a26ecab26be21db6dd58f48a503366`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6469811a4ab34a62c67d84f604b501ba4a09f3f551a67f3731cc75149063470f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cccfd547541ee21d87fdd8105404ba248819443d1a4c4774bf6e72de5ad8846a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a203bb82240d8791c07ee137b5c362641ba5a7d2fe4ca330c0663c2cdff0e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9596fa40630c243dca03e9b10820a9e7a1049cb4ae1a6136d09ddfbcc7010485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f9e1d6fbe3155021ae499859d9713bd19cf1204c4e4503726dfa797947850f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fe3d473f81d4756482732104e57cf0f899340640b2528584bcf6ec7062865b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7854920deec8a12ab2421cdeb1e764c238cfebe098f0436b5d99d8a94d097147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40d515c9cbe4d4bda2e82f5c026879d9cdd579c01c11247e3f340225e8d18a7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162ff7236f857931bf9d4b6255b07f1575ec81170386e33e9de836944307ee16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `512b4108cfb15e2463a70ac32c8f6d2288e7a829eb8d64085026a9a152437552`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0092dfb0a7391f3f221830270a7c6724da450e6a11747bb59e122ae759cd695e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8584c1531bc739eb1596c0d3d670138ea3eb3e7cf4685fe5d68de08e57e2442e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ece51f66fb6eb18a77c6bbf4e8671de470b7611ff8c1339c98d653c037cf4c57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a33f67c71448f6c69bb740e257d95c7220533859045c1677842da460734c77e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `651c1a2c1787244f40d258f38fc09a1c597d7aba3b5546a63b1d2cc812856ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b56a5b6a93097204613db561b437daab57bee8ec6d70404f3faf1ceb38c1282`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ecf4147e44c7f51edf34640b69c1629a279cbbdbe4085252d0a76512025c47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e9303bf4b6fcd9a4a82c1d737a2e55e360be918068174d7d872abb90e2a1e64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `288de9d81c6934b3da3e803779b74f2fe6afdfcb971b32fb4e2902634c7ef2ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f9d43c18463493719c8f68888ee8bbb37656894b8f71bf42de30cc8f53a0163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `281fadeb4f3eef434585f99dbd3aba46dd3d68abc48fd09f79d7a7b7cb436c2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f3797b7a653ecf40e6ffbb9a6c15684f4148487abc0b3f7c041f129a26bbe98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b50a5b6f751de8e7fe668fc6afd8b7ccb0e8174145ecda121db69903082a032f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f105dcb0ba83f806e659600a9609cdbf5d6a59bcd950456c5a55b035eaeb10c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49506419b77c9f1215c3b4226ef8e499d2361e8f7633c34384b9dfc0c6e40e89`.

I checked the pinned Go 1.27.0 declaration and the compiled Lean observation against the native private call. The helper obtains the counts and writes the prefix total before adding each slot. In the nil-frequency path it advances in order while the source aliases the destination. Byte variants extend the slice to the fixed 256-symbol alphabet. Integer variants use the retained view length.

I ran `go run ./difftest/index/suffixarray/buckets/review` on darwin/arm64. Eight independent literal rows across all four profiles passed. The rows distinguish using a cached count table, separate alias and nonalias behavior, preserving completed counts on a bounds panic, the inclusive and exclusive prefix totals, and modular accumulation for both widths. The author comparison covers 2,908 fixed rows and 60,000 seeded rows per declaration at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/buckets/review/main.go)

Scope covers sequential access and disjoint frequency and bucket allocations, or a nil frequency input. The model observes returned views and retained backing. Arbitrarily overlapping nonnil buffers are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The 64-bit bucket model writes the exclusive prefix sum after selecting the cached or recomputed counts. The review exercises the nil-frequency alias case and native fixed-width prefix arithmetic, including boundaries at the largest positive counter. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,908 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `0896bc3c3f55eda181f27a916ff5b96551b5fe4b46a74cf488ca4a7d9bddfdf3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
