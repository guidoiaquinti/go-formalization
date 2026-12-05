# Independent review of `slices.SortFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/PublicSort.lean) · [Comparison](../../../difftest/slices/public-sort/check.go)

Evidence SHA-256: `660571dc47727e9f0026f8e8fd296d3b32e4b432271863b09a98761376e6a959`

## Independent review, 2026-11-28

The source sorts the original backing. The new control distinguishes buffering the sort and committing only on success, which would discard a swap completed before the second comparison panics. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `b0f2e61ec3edbfa476fa54ab4e620f41cab2a137c60e645e9c2056b7ebaff4d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8d895224364df3d3fa6dddc8dee7498b74dd237e12d69eb5c3e215c5b07c717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `703ab7dfb06169c0a7336ae6a0cc0764b4cc50657e178aa7191e2696029e905c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `934d83c6350f04ef797b79f89ae0ad27bb274d2e1777fcdd3303ee1e8d654e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd59712acea69b473e10bd6348bbaf3816c89084f39659faed46b88ef42b7535`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d23855a73c9fbb2def5616ad41a9a28e716a7f27d115423fc76fdec0ae2f1464`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec3f6abe354600fd4c12a2183d301fb116fc87d562a836da2489d2d13cce312`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af23662bd3c740c90467a46ff9407f5b6eaa96dfd707f961ca5d652deeb00ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad2886980d30abdecb6c9cf2ad924d1c230b30f1831a2157d2814f272cb83e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4de2c97f392234a61b8f833d0f6526097ec0289713165a50810b20eb3646263`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8553f2b984c7f95815b91d307769f5ddf27ed95141b79d6024ffda68d31e37b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `315bb9330cbe4ee258bebf42b68ea76782e2df8847715ac089d43646165e822b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cbc6697fba2594e05fe6431e3370480b962798d3353f5aaa13e9d7ad755c2ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a96feea6540073fd00cda74969b8a34f12ccacd25c1941288db9b339d8557464`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eb5bc034e3c023b94faf22112d4bea686e99f5c2181379fd1cf7d41465ebe3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8978bd3d3e1e855e9b889f9fd42bb38745f700153e20b1ac22c44c18771ca9e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec746836ee2bfec0544ecf6656c6820fa236c4e7674f7efd303597aa7b3c4344`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53fa8ef76b17466178215d18a06918eb7575ab136ed0c618ccaf07809a6388e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ea3ff13893bcf1aa33ff727594b74a8d92e05635452c22ab63b66e33ee00db6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `154146a0f57d84dfb3ee7ae2a24c4b5b41e35a243f991ca9a67eb89177269bd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7102b1f21295ecfa7058ae21788c4ca100766d8d715f8ce7728df6290594fd9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a005fc88b321ba58fb6ed0586394ae2ff96639b3d047e192e1f27721b9fd23bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08b0f4d5978f9573b19270f7f530b13c282ebfcac9e41f7441ebed0597421c56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51cc50c277b8e64da43dbc6a1f4dc8f655996438004a8d230933c02857410f68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c6b21d710bdb6ca7bd96e7209ca167ca74d0b4a4a216ba6594370bf939d4499`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `518d1ba7ea31a560c44e6c483ace94c95555accffca4e9267cc928516ca79acc`.

A comparator panic on the second comparison retained the first swap, kept the panic object, and stopped the ordered callback trace. A nil comparator succeeded for a singleton and panicked on a pair. This rejects rollback, eager nil checking, and extra callbacks. Pinned native Go and Lean agreed on 66,563 author cases for this declaration, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Slices/PublicSort.lean) · [Comparison](../../../difftest/slices/public-sort/check.go)

The reviewer replay adds four hand-computed Lean rows and separate direct pinned Go controls. The scope covers finite int64 and binary64 inputs, scripted comparisons and finite iterators. Arbitrary callback mutation, reentrancy and exact allocation capacity are outside scope. [Reviewer control](../../../difftest/slices/public-sort/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
