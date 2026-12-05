# Independent review of `index/suffixarray.length_8_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proof connects classification to exact half-index updates, including the terminal zero, positional packed byte encodings where applicable, and unchanged cells. Replacing the terminal zero with one failed the universal proof. The comparison passed 69,841 cases per declaration using seeds 17, 2718, and 65537.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Byte symbols with signed 64-bit suffix storage. Length-matched text and logical suffix workspace with representable values and additional preserved spare cells. Unmap takes the actual LMS count and a valid compact permutation. Malformed internal states are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/LmsLengthUnmap.lean) · [Comparison](../../../../difftest/index/suffixarray/lms-length-unmap/check.go)

Evidence SHA-256: `a2980f725612849aeaac04e2f88df5a7af4022693803b6b41d162d71ee6e3a61`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d333e3e6d2b7f425646e480f1c92acd445a9a7ede3e7b8a9bd2a6de7a51ca71e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95b741e36252beb57714444e181eb840d15f58ca5d845c09ff3ddf144c3043cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c01acc3eef9486e1efe5da3dcf6836ca84804fc3090cd54bb2b915bde253825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c5c1a9319a80144f430db47d9e2c01ac6e5f8c06c1eb906fdd5945e26f69a3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab8cdd27d2ad01fffd299017b4ff95f7c35f8837b97ea2d07366f57a8cc100f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c8de6ed92cabe803f73d8ed2fcff37f7257f98898d805d59b845693dab7401e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f86f86c79b7a109706749718f6a27a97eff4c1a25c3c532f123a9ddbf91f36b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21d1a8e843b7279a3cf59655844b7aa180ad257b030f3bf07ca243f2fb89d468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1050ae3bf47c68e93a6bf4d91cc0fb86d2c76693efc92b0465b8771b871812aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `833c07a5572ea77a8fd4cd8d247d27e8bdd2088cf61c7d1b96dc66ef7ae704d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59db6577ffe8c37a0e7cc99516947443f0d6a3cc914dafa140f928c0bfe7646d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f4513b111e9d4583e3d771ae9f9483b0d5a87730ccbf559c134540d7be75711`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd69a7cbae75128622d287fc216c0c9248f043f9d2697a60f6cc63502fbe946b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1cff898058a18c2ec3821f58b818c41d99c6ed81f548cf417ae23675ac4fc44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `018ad2e29a7c04a908803ed614ec231f96164f3e6575a5537096fff210c4f8fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4b1149e1486d844b1d505cd3bae8cca2639cdc13495a040ae88b30126f7a224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f0b78da82113935d51a7e04f548a7c9873ca8a4463718cb1920b09c125a91ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c00de6a9c6556be51d060850a535b4cbc76ae2486a7b0e785bad5ada88b45cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6f5c8967b7043e15bdedd6547f76fcbd1dd57c1706a04c6921c4c56c671e65b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cfd533e87f1e9d86719101bb86ac619d5709cdb5b7ca4b342854402d535fabc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd0d673c31cb54af00fdcebd29128ac686a6dffa60d9ce10f868ebd317b5674`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `461e32f03d74ea420007feb6682f3e426b156921334a1b75c0c8f4d697491431`.

The pinned implementation writes the terminal zero and uses unsigned word inversion for eligible packed byte sequences. The 6-symbol control requires an ordinary length in the 32-bit path and a packed word in the 64-bit path. The proof witness separately checks a single terminal LMS slot and preserved spare cells.

I inspected Go 1.27.0's `src/index/suffixarray/sais.go` and generated `sais2.go` and replayed `go run ./difftest/index/suffixarray/lms-length-unmap`. The pinned native and Lean comparison on darwin/arm64 passed 9,841 fixed ternary texts of lengths zero through eight and 60,000 sampled texts with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/index/suffixarray/lms-length-unmap/review` checks four fixed Go and Lean rows. Three rows reject the no-write mutant for this declaration. Evidence covers valid length-matched workspaces, including retained spare backing cells, and valid LMS counts and compact permutations for unmap. The wide native tests use nonnegative scaled bytes as symbols. Malformed workspace states are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model stores zero for the final LMS start and the inclusive distance through the next start for other records. Widths at most 8 use the inverted packed encoding when distinguishable from a length. A no-op length pass disagreed with three of four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e78cea8020be4d6abaadd3d8a4fa726677303e80996af2507071a0ab5a49290a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
