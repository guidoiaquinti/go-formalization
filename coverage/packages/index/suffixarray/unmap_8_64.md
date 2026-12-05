# Independent review of `index/suffixarray.unmap_8_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proof gives the exact prefix lookup, text-ordered tail mapping, and unchanged intervening and spare cells. The disjoint layout follows from spacing of the classified LMS positions. Replacing the inverse lookup with the original compact ID failed the general proof. The comparison passed 69,841 cases per declaration using seeds 17, 2718, and 65537.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Byte symbols with signed 64-bit suffix storage. Length-matched text and logical suffix workspace with representable values and additional preserved spare cells. Unmap takes the actual LMS count and a valid compact permutation. Malformed internal states are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/LmsLengthUnmap.lean) · [Comparison](../../../../difftest/index/suffixarray/lms-length-unmap/check.go)

Evidence SHA-256: `76f0842f0a1dc579209487d0e0be8aca4adcb247bf4391defc147faf40671cd6`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1563f65dc10348ed11bb6fba5d18f1e0cfac8bb0e90e26ef76b287f94d96ca55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `227242a67d0221d336d40646734599ed63eb5197455f3b5d86be6ca588923cb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bacc3fae70018860c6f5e6463797a2f4d36eb5878c4138260c28888a33ff1e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b15dda2ff234b9f0b349255b7244dfdb04570aa68070c5ab8260bc8abbbd26d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e8d1b7412476a749f46fb77d1c05c2f79ea63a4773cb7e57848475e6af4bad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34d82891377865b234c409ba47bf3e33690ab3f116da04b564a53feb5b600e65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `964791ec049be1169d24f1b7dd579a6638da1d51d93e1e5aee74f28ad2cf7211`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68103517cd8800ccbcad96109eab8ff4b5823cba2e3dd17094b39e7328b6ef33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b062106266e00cf03cd589a331d640a3141b348c23c5aec8b4173d1e89b372df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd604a3f587fa3431982f7567f506f53d7760cdb59be12e34cdb50aaede66d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6142ea5fe8268d2733f6331af9b2038fd3cde2749a16a0fea3bfee1db6c5ee8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4a01d57d2e45bd59afa4a9b440aa912fcffb3b2c757f1d384d4782f2cbe5558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8feb2ba39835a2aa0cc66040beb470680a0c0c61766559cfdf1bc7ada3114785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef563ca3823f501eb0c938f25db5c62cc4566d06883cbddda86940ca8c53a072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63c6f8c2d9d70b0c749087765f6cf401bfb9ed0590c26460d6355f34b3376a97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0725f70e27134a66a01fb096bb46db5259f4792877388c2bd4bf5ac2d9ef5967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e70dcd97017cbfbe4d698ebbee97ad7118671168521651a89e1560f41b193a57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ab916821d0013e63c4f97f525fe138844dcb2b06175539bbaacb9a972545591`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de28ed5642848bcec715e6dac35d4e5c6f7aed81cb0f4b41dfcd6a5177dcc9ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1cf56945e1a524a5384edec1f08c291da53d7b9d24c05eb38f2a210559a95fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `672c1293c31739fdb1b4b91f4ac603880d78ad78b98b776afa0dbd76fd99d248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5692c40d10b7928bdae71d04808abedd68347a3c35a4c00604274b753a5eb209`.

The pinned implementation writes text-order LMS positions to the physical tail of the logical suffix workspace, then replaces the compact permutation in the prefix. The reviewer checks an empty mapping, the exact single-LMS proof witness and two nonidentity compact permutations with unchanged middle and spare cells.

I inspected Go 1.27.0's `src/index/suffixarray/sais.go` and generated `sais2.go` and replayed `go run ./difftest/index/suffixarray/lms-length-unmap`. The pinned native and Lean comparison on darwin/arm64 passed 9,841 fixed ternary texts of lengths zero through eight and 60,000 sampled texts with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/index/suffixarray/lms-length-unmap/review` checks four fixed Go and Lean rows. Three rows reject the no-write mutant for this declaration. Evidence covers valid length-matched workspaces, including retained spare backing cells, and valid LMS counts and compact permutations for unmap. The wide native tests use nonnegative scaled bytes as symbols. Malformed workspace states are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model writes LMS starts in text order into the 64-bit tail view and maps each compact prefix entry through that table, preserving spare cells. Omitting inverse mapping disagreed with three of four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `118f44018d13cc5f9e1e91e6627b1eb188e76f6ffa51cc61b2c7cc3c380f8b27`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
