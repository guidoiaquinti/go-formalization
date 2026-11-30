# Independent review of `archive/zip.headerFileInfo.Sys`

**Verdict: FAITHFUL**

Evidence SHA-256: `55312d655774ed76cde561780401fa1b58d530d652be94efa27b73e8252c1562`

The call returns the original header pointer. The control observes the identity rather than a reconstructed copy.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,521 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected nine altered observations.

Previous fingerprint `d15d9216a6bf98881c0ec92c30844433adce4da3a1ad32deecaad3e3b6f444bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e27a0af001ddf48b0962b6a507b7e0918d163b61741a8a48f3ec5935b40f7f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a81bea4bc75459ad1591c641d8633f15c45867934b3af5045702751cea3ee62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e39dfe588ce3db1fe9cb553a7ff45b8fd2fe2bd4d30f2b195b759afa0438135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eec2d06d4d9bdb96bc9edf09c0c525d0ea99a072ee77ee75f33a8152324505b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca141ab27f019d2a9baf6ffcab49bb3f8ff355688967937fbdc969be4bfe1452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66ebecc96c6d2344ef7d0293b0b08ea32d85a502481eb0db1385862698859ff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0b826ee8fc2818d044ef5ce210a087108b57cb861c4ae946bfd80a332d7164b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d83e104b85c93ff89e019ceca285008244e2f6de49f5daa328796c2155e3961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31e6e87a84349a5e9d866145a7f712e3ce1e40d696b9d520904b9474583316dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5a55acf67e5d6acad051456c998f40b1c4aa958d3246ae0587357f8d1738017`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8c8eb7942b593802dddb7adc446085315fa17497e2ca2c0873f9095d1a3a1c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3c551eb7de6e027f9e5b947b5382ac989e805f9d9f94c911ad4469a605b48b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223541c4a60ba258902cf9b2fae017d67ca28cb2d2c264fe59df2ed2c57f23a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e96c4ad0d0e47bc5ad916e9faa4759fa8d1dc3eb6c45ca9e404472fcb10cfc19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `596ef88b9bc54b3c2fe4e14cad3a5e8bf81052a45e835d65db8879f6fb495cf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec8bbbc0f055cd326dbf58d1924d432164ca274dc942cea8dc26a93765f6fe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62bc676b3acf1e7fc7b0b42c943b1742dac189795200908421a405a31a6f6cb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e940ea449ef74ca3a484322362bac188278ee881d2b99c8d63592a767932c4cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6531b705c6c6ce0ef783278d6547e89ccd39a30d27952cb716036497581328e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `113f30a2f718bab25b986cfa55b95e02b8a570730e9e05fee3a3a25e586e0477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acb9ee94a59f41c705f61d1a93c89ac403150534f35a4b59a300346cb312a0ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ca8ec419d28568d2da31ffeec675be9e817a3e95dce7f39286b87131557cd80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a98253e5d2d6b208fb89f0e9cc53e5a0b403a17a059a299773cdcdacc44201d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46759e2e253fcbb0a3523562ed2426286906a335c28cff4e18a3f88f2596c8c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `397ca206aa1f7caf9231abfc4d3ef52adafe3d06d7b3efba07a1ee316688500e`.

I reviewed evidence commit `f8984ef` against Go 1.27.0 `src/archive/zip/struct.go`. The method returns the stored header as an interface. The native nil-receiver fixture distinguishes a nonnil interface containing a typed nil pointer from a nil interface. The Lean identity model represents the nil pointer abstractly.

The pinned native and Lean comparison at `go run ./difftest/archive/zip/header-info` passed 2,521 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Six independent rows passed with `go run ./difftest/archive/zip/header-info/review` and rejected nine incorrect outcomes across the group. Native checks update header fields after view creation. The Lean identity model abstracts native object layout. Nil header inputs cover FileInfo, Sys and Info. Field accessors are scoped to nonnil headers. [Independent control](../../../../difftest/archive/zip/header-info/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
