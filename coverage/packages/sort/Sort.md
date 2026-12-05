# Independent review of `sort.Sort`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/SortEntrypoints.lean) · [Comparison](../../../difftest/sort/sort-entrypoints/check.go)

Evidence SHA-256: `dca4d7a3d7b663fbceb4aca3ca5f05754cb0b0d3ae3ebb58fdb046a2be6504da`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `314b36ca740f65dbc6d6fe70de63cf494926f93bd4c16d9a2e3107c296660f7c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c12777db17ef51a7607a4e5202ba1d28ba1d11d841ef6c479c1af0a1d3ee7697`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dde646f67aae100d3bcea705dc77e3fe66cb19e151b7e0786088482c2f598ad9`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `165dcf023c17067c595d2d6378d19d6526188d499bfd23f99cfed0aef53a9074`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `843b10646eed7e2689f2937dc6858570d570193cd04bc5e52de3a1ca4fa0dca3`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `39b4ed6ed0615620e2ea80180dba759ed6ff29329b7fa8c9dd691c0440752425`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `69681c0664d77838aa32ff0ba2e22446f18a97548d94d2dcd88b70ea8b9a5e62`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `c660c260603229a8c3fcd83b43948fab8e55d78b6465b216f2709dfdfa57b8dd`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `ef3d4e437350b7fe8cd13c04629acd5d0cd0a30571189a122b62d3c2da5604f5`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d8f3e33e2329e78934259aa59dbbddc19d157760d25f7d9429588d00ab6080d8`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `6079f9abca25ff97b7d979cb58bdb037cb82c68a0784d2eee519b5bd3545fd1b`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `a8537b76499556150b473a2b95263e94a27b2285fea2a6bb078f69216d2b1812`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `d2e8a0865453dbbbe117d62bc33572d4ea1a4098d86cf803a5fcda2fa6ceb558`.

Go obtains the reported length once and returns when it is at most one. The Lean wrapper dispatches to pdqsort with the reported prefix and bit-length budget on the scoped domain.

Pinned Go 1.27.0 and Lean matched on 77 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. The shared control matched ten independent observations and rejected three mutant outcomes.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8b1aa7187bb2f7534d9dab3078ee6c09063d1002dc034e70c3535e1c4f7c4ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d842981360c69f30451ce152621db090c1e9ff82caa5062c04258a3e557d8d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb25066bef39486b26c3a967120de72a3c66754abbbe45a1bfbf10d87eb37de4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0e8b36ce98ededd4906e6f809d33d6c097e5248ff91b82c6ad3b757a6d916c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deffbb4041f7b9c877768648ffbf4dc840b593f98c0e8b0c87edf2d37a23371b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7ce2c447dfc104639bbc584e37009f87b469019b38ba7e0d8f38e4e0cff8209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27e7197581244a71d221784f9529b4600adbdb19f835ea73d88bda96bef3db1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86d04848bff09de96a730168ec9ddc8465bd1a7eb637de1743989b179cf90459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `202302a4ef3445ec48c904597a1b30cfffb69fd93422c18b9233578518d2e30e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b85ac3c18da29d7459edd585a9c3f38b6b960e8f37115d12399a2f6d10d4dfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27b67edc9e412b42bf3e98a4e1f83cd07cee050b8cbf7f6e36e0a04b0bb623cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f734e887a7cc7845bbe412a0fb6fb6a20e7ead9fefa99937e327ccdbb941ddf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdfa07f4418a800258f90373fff6bcd4bbb461ebec26a226fa041280ea144bdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83bee6704707ba96728cb60e8e1715c5b43ac6eb6144996dd24991f045e4e686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `563524b8f98c7cae04b296d6e96c5c017abba09d002646634829a84117cddd89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8256f7dd23ae2fd85eab2ee53445d7c75dd670afe1fb7154c429abe8fb9d18b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6856c68c4278998df9dae591685b8711c839360f2ebd079bc8b8d020b9447f38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7161b7e9c789dbcd7d0988ceeaf4b4ae37f7c45c7fa18153d5500151d784fef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03477245491e739b9ba41a4603da33b22ffdcccb01f9edbdb854f6ea6229979b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45d5b8e32791c93e7d7ef50f4e9ba753e3794570591a413f220e7c6958162e59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b38e46489f779d3a73c42955cfa54db88dca16f09b8870d7faa2c84eb9fcfb1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c08888baffe7135cfd9dac792e60e3c180e2977d521c7f8b7bd9cb779c4b33a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e34826f90b08925a93fd916c550aabace071f5cd16aea29805fd673bb77e480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66bdb424b0a0b2bc906b8bd95df795d8a2e961be97bda6fd222e75739642290c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13c7a17829925e84aa3dcf30ee731bc94ce157864c43c01f45c568bbb91e0dd7`.

I checked the pinned Go 1.27.0 public entry point and corresponding Lean model. Reads Len once, returns directly for a length at most one, and otherwise sorts exactly the reported prefix. A nil interface panics before any callback. The native comparisons invoke the exported declarations directly and separately compare the resulting values to an independently sorted copy.

I ran `go run ./difftest/sort/sort-entrypoints/review` on darwin/arm64. Ten literal observations matched pinned Go and compiled Lean. Recomputing Len, skipping IntSlice mutation, and calling a nil Less on a singleton were rejected. The author comparison for this declaration passed 77 boundaries and 60,000 seeded cases (17, 2718 and 65537). [Reviewer control](../../../difftest/sort/sort-entrypoints/review/main.go)

The tested outputs use signed integer storage and reflected integer slice types. General callback effects and arbitrary element layouts are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
