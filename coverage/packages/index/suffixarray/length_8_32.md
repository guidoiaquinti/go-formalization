# Independent review of `index/suffixarray.length_8_32`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proof connects classification to exact half-index updates, including the terminal zero, positional packed byte encodings where applicable, and unchanged cells. Replacing the terminal zero with one failed the universal proof. The comparison passed 69,841 cases per declaration using seeds 17, 2718, and 65537.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Byte symbols with signed 32-bit suffix storage. Length-matched text and logical suffix workspace with representable values and additional preserved spare cells. Unmap takes the actual LMS count and a valid compact permutation. Malformed internal states are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/LmsLengthUnmap.lean) · [Comparison](../../../../difftest/index/suffixarray/lms-length-unmap/check.go)

Evidence SHA-256: `6ecdba2201d007f09169aac63f3469e947e6374a4924cc09c20aa95b17daeac0`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b147809be1fe7dfe66c559bacb3662f88d91dc1dbb2d1b0b8cf8293d5d7fcb0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90a3d3c304c66f4b337ae23ff1be30809cd3e8008a7c176a043fdc0cdb79371b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4ae180c960b63aae0df4fb62c4bf5e2663e5edac9f894bbaf63be00a52ed7ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93acec47c677e47f437c3e0c841fba2f600c3fc6e1f03c29e7811753b4a1a5de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ead5e0b4b5c4694dfdfcaa0a17a236720d442e05d2dba449db1f3747f57c54a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52f6aa18cbb37917d54558bd9b4b2cb6e70eece08ae88d3f71afa9d67cf409db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fca887be8ce6cb28c29421c0b4409f920bfdc66a02427741b80dd3080f9ba1e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04128c87cab3076d9852bbae8acc61c563f9ea99868b96f9e33338f43076b54c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab0b94a26c10a23b7bf85908c281e1fc14f134597fbc22322d54a00a3cde45cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc4f69209a9716d81e2c71b324e9fb65a6ac5e2226ad59d1f320c0678fa1480b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc4048b88e0d4294bab7e99a4eda14bffad2d0e4f61e0c9a39efe3bc89fd3742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c475099d659b0baf133d600ad950228ebd4abb0c0a2b104107d33a23accdde4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a3b0fef54084894f29e04b03af5ee590e12991ceb430e7c3fa7b6995c670191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ea100487eeaf0d9f6c4a642878be3190f48961f5371ec621cb9504309639ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ce2fdeafea4df1fdb77705afff0d546ee09c8d51e98227e07f7ac45643f03d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5052aceea3c77b3b36f0a775272f21d2a1030b54f0f103837cff19e43f46523d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14e1d7830226f010b311bfa1d6328dff39c1946430232556c1e4c66eac29b9d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb19f7bc3d46852508c3ef23751d7ff85a42033a6a266cc9664f53ae1bcc3cbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7be5e11121114606ba0b0ca63abf8ab58051391e5ff5cf1b3c2b5d36d87cb19b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f326f995100d421e681f30ba2a9c3005787e153f8f199b7a6c53474472b5dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca359a58fd54a187f56b9e9bc2d85cb3aea70c96a0826905e52fed68a94eb015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fda3bb4e886b377fb10f4da93287382e1ae2273350eec354542a2815861414c`.

The pinned implementation writes the terminal zero and uses unsigned word inversion for eligible packed byte sequences. The 6-symbol control requires an ordinary length in the 32-bit path and a packed word in the 64-bit path. The proof witness separately checks a single terminal LMS slot and preserved spare cells.

I inspected Go 1.27.0's `src/index/suffixarray/sais.go` and generated `sais2.go` and replayed `go run ./difftest/index/suffixarray/lms-length-unmap`. The pinned native and Lean comparison on darwin/arm64 passed 9,841 fixed ternary texts of lengths zero through eight and 60,000 sampled texts with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/index/suffixarray/lms-length-unmap/review` checks four fixed Go and Lean rows. Three rows reject the no-write mutant for this declaration. Evidence covers valid length-matched workspaces, including retained spare backing cells, and valid LMS counts and compact permutations for unmap. The wide native tests use nonnegative scaled bytes as symbols. Malformed workspace states are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model stores zero for the final LMS start and the inclusive distance through the next start for other records. Widths at most 4 use the inverted packed encoding when distinguishable from a length. A no-op length pass disagreed with three of four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `933a292e4c9d63a147b9a57020c23dde9de9f8305c4b9400b292eaf8892734d9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
