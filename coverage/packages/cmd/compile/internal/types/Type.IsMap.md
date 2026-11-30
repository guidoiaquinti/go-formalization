# Independent review of `cmd/compile/internal/types.Type.IsMap`

**Verdict: FAITHFUL**

The pinned predicate returns exact stored kind equality, as checked with positives and independent negative cases.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `4d12fb972a689012280c4472aa4b757bf021f00a661bd970bb12bb0a6e06f32b`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `1713b15d643177c6359f981d71fa06cd8f94c7759f00e2fc2859eb176199a425`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `019672aef4084ad21684bea14d76a758bc8695e747c8907901b9774ca0f7ea8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1f1fceec0e12abd5817dd3f3eeecfbfc75ebd144e437af6d6b823c21f4d396a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1804243b4e9115e49abae189757261e9aa2b1bace50f242005265190bf86eb1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57bee05c76e43902448e1c2da54b360f46831f9612af38174b56b93c1526382f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c1733a76557eceb44dfab4700e464eec2527be635b8a2e6b1cd1dce654bed44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72da89fe3a4aa5eddb891c9b14928618d097a08545364236af1752b3b5b20c7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `212bc6077dd8dc31be9cad54f076d593010672ffeaae3be19adc48bb8a10eff6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05915c8bd17d2a601e6ec1da043aca2830eae4bf65fafff596fa0f245e25851b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e153d308e798fe326ac95d6f959bd5fac12b141110111116efb9b43d352e9910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b231d3a93e2da0056d65b09b460c95d7d9f5b7857e3e4642531a081346ce1421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3230339d22c81ef4e9af8d93debeb29d78fbb3880652c520d99bcb0f1253220e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75bbc5c22ec24b7d23ecf8776eadcfa1fd870d6eec09cc8cc8717a156fbae565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f62ab5c9b055d6843d22a0ca72970a197d5696606cb16875c508ec849aa082e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46f99fd7aba298d68d15e9633d0cab093680a1084e7e8c9ffd088cc5de5bf67e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46aca1045962abb57ecf856804f8b291380a42d4ab95abe5a45567a5e28b548f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23eb61922956e4b4f7a9b33dbdf527236fe3fcab305e1a6dfe1270daa006af62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06db0eb7bf9bc419f07c03d0d5e9c4c210bdf6fe19e12b28511acccb859f4d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86459416146f59b36dc15561d25fafb758e3634ad8e2147127d707b1af410e89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e24b319154f699c06725a7bf58e6136cdf9fa1c73c0195213c54ed532cdd9b2a`.
