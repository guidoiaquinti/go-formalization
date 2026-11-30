# Independent review of `cmd/compile/internal/syntax.lower`

**Verdict: FAITHFUL**

The pinned helper sets a bit in the signed rune representation. The control includes uppercase ASCII, underscore, a digit and a negative carrier.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the lexical oracle on 8,514 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures reject nine mutants. The scoped kernel axiom audit passed. The scope covers portable numeric IDs, valid fast-table accesses, signed rune carriers and ordinary ASCII identifiers with at least two characters.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/token-helpers/review
```

Evidence SHA-256: `8842ada13f8ceca69af2f812dc72dd267d562096865677020fa19dddc59d245a`

## Independent review, 2026-11-28

The source sets bit five for all signed rune carrier words. The test observes numeric rune values as well as letters, and leaving the input unchanged fails four fixtures.

The pinned same-package Go overlay, lexical oracle and Lean matched 8,514 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. Seven reviewer fixtures passed.

The preceding digest was `13b8eec3a88b496b2df12910594f927f8f0dd9052ada47208234d54e03cf62b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c18a277b9f3ac3d0707e01eae40260cdb81dc525df6c0adf4a236da6c723269a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f31928f77b77b0709fe65735e1e0368b285179e834b8165817833dbf90a2c531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c9d845bbd204b7491142db945387e333db4f88eb2b409723a5ee01fce3d0618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b057124a0647fd8903c4c57a87fa20f703ccb39f3024b672c9f7709895fd001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5754990fa0dce0e69260d82c3781380614a207a2973d7d6ff354a8dba25e5028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad2e8cdf976d5e199f8d2f840846b559b543a8cfd8c8ecb9be214ea3042e18f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a746dda93683311bab8df5f190401f2e9c8ddcc6b091667208ff0e539c1402a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22e5f3ceb6e6c5e5f18de19446ff303b95fda33499a7281194b8ecab42e421d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e64a045ec13b41e772928636cd16819c7a8345ecdf34c0eefd8173d990cda163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1caa052f8ef25df6664dbe034200b384dbda43bab897095908de20f18543bcf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5ad8f4de2dfd2c42813ab1bc4c49801837aee5451578a4ee126b17a4ebd4f99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b66e2b92d78681a7adcda7ece38897a6f52a7cdacbfff9a388f91e734afb2b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9c1a52b0e94c23b76644139ed06a7b769b7f9b97abe501defec2468f21f8436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a24df3162ebf893d3169685dfbbb376d27c2c747240f9c292566243aebc65222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c873b1126aac17728d013eaf8242c45094d67f01675e9f03de2c1783dc94be5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42ad2f137ae1be13801de773b06ed7276116669273c374cfd802c0864a68770e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e48ae68cb88a01c7fb8d8822def2d2ec30f41e8bb5afa67b73ac9e07667597b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25e56dbe5049666a69e21474a30ae1b5d726e6338c404475cdc77cf77a4878d6`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
