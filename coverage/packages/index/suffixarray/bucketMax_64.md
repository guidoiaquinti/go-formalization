# Independent review of `index/suffixarray.bucketMax_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the per-cell prefix sum and preserves untouched cells, including partial output on a bounds failure. Interchanging inclusive and exclusive sums failed the shared prefix theorem.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned same-package private Go overlay. An independent histogram and unsigned cumulative oracle checks full backing, partial panic writes, selected capacity and frequency output alias. 2,908 boundaries and 60,000 samples per declaration at 17, 2718 and 65537.

Valid slice geometry and finite feasible arrays. The frequency and bucket slices are disjoint when frequency is nonnil. Nil frequency uses the bucket itself. Includes cached values, short views, invalid integer symbols, signed counter wrap, and the bounds panic class. Arbitrary overlapping nonnil inputs and concurrent writes are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Buckets.lean) · [Comparison](../../../../difftest/index/suffixarray/buckets/check.go)

Evidence SHA-256: `a22e9b80225ef7a7b2fe3cfaddefaf2c0329b2654027befb8a4f3c9fd3ac298a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e78e28fd775b75e49fb024f42e562162b08983c74bcbf22c3c0eb182b8093b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38e665b6f5a57a5655225b12624034c4f921246a4b054afbeaad325905f91544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6a5d2ff1fa0fb5f938520de5e542a4996de04b84ae3c126d4286a8a50132e62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `158d624a2b5278c96ef74967fced4b7ba75560f42e7903d46474f483897e5613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc76e98f6c2dc77c8d824879e2b2e2edfdcc8d8bbffec197f8e24af0ca78f442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `168d39e568e26930af2e3c00953be01e79dcab8644073d0191e3094fa22d5c30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c2441d85198f245d9c69f4e3eb1835993aaf757748e5b3166e68aeba5fdf4e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb8d27363318122e8b8916244b94c672d13fa70a622de841fea4381717d34692`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09e259960431b1819bf587e0638aed4019542a4dbea3630ea0af50b534b728ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6a08b7a0537cad69f86f26758c074db21dc1801b60c181d000609636b745fe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ceee59ef1796494d7e1a0bcc05c3c998f0d3625de5cb537901cb54eb91e619d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c82189968516150bba75a16e5d8433172775a15c5b7c41aa5a81cd497723a037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84375ee6871c21592427eb3aad013aeb12d48f31d64355ae95a4644ee4b21141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad83093ac516ca65a912e80faab60f2256a911f433e32a99d45fa1eecf5ac387`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dd83f8088e162ea83b5bdb862b96f65e3d4af263f37a8edff0a028d60afbab4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92714087f722f67daefc58873c13fc4211283fc044ebbc60b73eaba2021c26c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea62bb029af633d022a2b3faeef53256247097e393639b915d139d9001fee8d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5baaeb58a8c080702f656e3ef8067fa359286a2e81827d0c6d3cc4b646d117e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd2b180caaebb9eb8a73646267cac1bbae5fdd2daab887d90c621e6b930257ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d7d20722cc7de282877de96d218f6b727a51296d2f645651f4865004633ea05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19733ce009ffef0ef259311de7da2221337a3f9f4c8ffbfd9c49a8690e3c8b07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d68370bee91b87ef5a15abf5c2a36d8fcaff184cecfab507cc5b9379e0771a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7cceccba3a2da73d7533f5f95f0d1e802d1aa3502db25ce7b20e867467cba8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1ee3edca947ddbfa19da472f8661cf9f4cfc84c162444d4e004066b38369409`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beaaffae5b1aa637892186b28bc94188787ca364bebd35cf6dde7edd8006bbe9`.

I checked the pinned Go 1.27.0 declaration and the compiled Lean observation against the native private call. The helper obtains the counts, adds each slot to a fixed-width prefix total and writes that total. Signed overflow uses the native counter width. Byte variants extend the slice to the fixed 256-symbol alphabet. Integer variants use the retained view length.

I ran `go run ./difftest/index/suffixarray/buckets/review` on darwin/arm64. Eight independent literal rows across all four profiles passed. The rows distinguish using a cached count table, separate alias and nonalias behavior, preserving completed counts on a bounds panic, the inclusive and exclusive prefix totals, and modular accumulation for both widths. The author comparison covers 2,908 fixed rows and 60,000 seeded rows per declaration at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/buckets/review/main.go)

Scope covers sequential access and disjoint frequency and bucket allocations, or a nil frequency input. The model observes returned views and retained backing. Arbitrarily overlapping nonnil buffers are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The 64-bit bucket model writes the inclusive prefix sum after selecting the cached or recomputed counts. The review exercises the nil-frequency alias case and native fixed-width prefix arithmetic, including boundaries at the largest positive counter. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,908 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `4cc2d57dd9044605c279d141b5e8868d1ab3509d72b0d288c2f2ebfb86ea084d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
