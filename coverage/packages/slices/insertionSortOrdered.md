# Independent review of `slices.insertionSortOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/LocalSorts.lean) · [Comparison](../../../difftest/slices/local-sorts/check.go)

Evidence SHA-256: `095044f5b4817721f15e705b15a99d73f59ec40c0f5a0e562c7c20f01dd77c90`

## Independent review, 2026-11-28

The ordered helper repeatedly swaps adjacent inversions until the new element is placed. The descending triple distinguishes a mutant that stops each insertion after one swap. The direct comparison also verifies the untouched cells around the sorted range. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `63dc67f2ff8976f95ef6c54b000b00c2129631eeac532478c462d14a3dd82c46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13aee2fb441dfe619b1a6c012892936df3c525f104bfac5888aa4281663675dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `378857bc45d785aa47ddef5cde028a8526cb3ae6cd326650717d4ebbf2c63175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0a484fe8b83af74b051bef176f4cce0151183c1103cb748ccac41577915ae3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37064c8c9f43e951e78f42437f9c047122c5cd7da56b6f9200a63adfde0286c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70b78039b6f554dc16c63768c2ebf6d729e061a3541fa08f66baccbfd812b278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71d422c1ef88895854e37f2a528156438f170ae5398b81eeb4977b7f9e368536`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44c99b0d8560ff261112b78cd97002f980cc3b1f7871180257455ea272b9e087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04e391f9334276e5efb36e92b6c08034936458cf151f2c688b8f5dc3601110c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a35bbab192a6e77bb8a7b8636192b33bb7141bbfbcf991e4a1479cc4c1594a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d4d60f6133ddb3fa525091b01c678401267ff8542a4179787d40f0688b2b6c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a577be8a95f585417f41a5a92034734bd4311f61c351981ae055c4e0cf3102a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fbf9210b6ba851a2d855e61f741147bed24a0f94e9299dd9b85acca84971cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1fe90eb43c1ebf95858e32b5b789efad633f576c0db774f94fd442de13ceb0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee2e864fee652e9f6f0b2486c90160b2e522312822ac472752e7e50398aa23b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6852839aaa62562101e75a419733104a774aa35ae8539ff4ecaa61dbd150e2a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0dee6516c7181150093a8b3881b9b1ce0879acce7e0420b9c6170ddfc6ae634`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e353128733b5949e664c6cd772b931b7c04e40f93754e1384a81943f3ce62b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ddb09f928e5920632875931b5a70bcd6025074d75465d1cbf75191d023f18cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f43e0fdd54bde1d6bbbc50cb3c19c6eb84ae941de38d80134d3bd186487bf46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e777534450a54e8eb1484eec9dc42d64046f15b0432f8216822cd9128d757b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c34237cb3cb7728da7fb5c56fbdc6bd446d43cc0edaad7e7d764f21b25dae734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e233ac7d59f04234465c8afd3fab0af7713e233c49d9e64c69d7fcfa62a8ddb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91b8d33711aac721e477a2a96c1504dc365425ad448d4843353026bb9aedbdb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11e74ae43bfc63b43451bcaaca9cd25c02fcd761bb4aa96b4fecc51547616487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f873e82588c77a09eda857685ec4ffe2dbdb25c5967eb6966504ec337a6dd2f`.

I checked evidence commit `d508653` against the private Go 1.27.0 helpers and their Lean counterparts. Insertion walks outward indices from a+1 and swaps adjacent strict inversions back toward a. The independent descending-subrange fixture preserves exactly the first completed swap when the second comparison panics, and a singleton skips the comparator. The source and model keep changes inside the given subrange. The model carries the typed panic and trace while suppressing all later comparisons and writes.

My `go run ./difftest/slices/local-sorts` replay passed 12,963 boundary rows across the three pairs and 20,000 sampled rows per pair for each seed 17, 2718 and 65537 against the pinned private Go overlay and compiled Lean. The independent `go run ./difftest/slices/local-sorts/review` passed six literal fixtures, two per pair, and checked insertion rollback, sift comparison order and heap drain exchange mutations. [Independent control](../../../difftest/slices/local-sorts/review/main.go)

The native observations cover valid int64 subranges and representable heap indices, plus comparator scripts that may return inconsistent results or panic. Callback mutation, invalid bounds, signed index overflow, concurrent access, and other generic instantiations are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
