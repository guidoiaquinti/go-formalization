# Independent review of `slices.siftDownOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/LocalSorts.lean) · [Comparison](../../../difftest/slices/local-sorts/check.go)

Evidence SHA-256: `0f40addba7318eb4c8813c1248cecb90828b9798b41b86991643ec3611a2729d`

## Independent review, 2026-11-28

The ordered helper selects the larger available child before exchanging with the root. The ordered control computes the backing produced by always choosing the left child, which differs from the pinned result. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `1e72f9ac6c71b4ebe4dcd3b7d826813840f7dd4245e3fb10baaf30e7b2be6d40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c88e87a235f57cfb11545eee41654166d1346eff026a7770ef4b3cef01f628f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3fd704bf2e433af3547f0b13b7cd9bae28d59d7c4777a9d31151ace1b45a832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35040088851cd54949e50d9e85b0687765b46790a0fd6a81bcb5f5d1a6e2653b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64252f3fe1ea21da7bb7bae6ea97c1fd907743b389af285da34bf951e3e9dab3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62440b4699e4c1ec912a027287c8fdebcac73df890a51a4ad19da2276f392b35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `751cfa26e56e2dd886295a9d7f5fe6f9d5c3ca586dde41defd0eaf517eab12c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbae001e0ec9513cedaa9ae4934b7de73b45b6de886116f889a1868f985e8fd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9f49b1df49d8336ca228aa97402faeaad909bd54b93d86c8418ce3336c21a33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dde0be738f1cfa619fd50b031f47d51633240783158a9e6868c2d7adcd729bd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62269f41296f8276ac29f2acaee3eab18dfb16f639767cedb8141b03cbc29228`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f855841ad0cddba999d55918d333510537befa56a32b34b5010cf74902b1d97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9353cdc5832c7d30a811af677a7be7e63b795e0176bc3d1e8a98a1d4db97ba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f0c814397cb8904a7c4fb25044ff112685109a1241de2f3e978a0ca9407ea50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f59b6eba0fb5a3fc774b7bdbe66b81371137a47f5cff7562196d6fc1d276758`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c68e0185147467b6e302092be0f1562b256bed904f839517c3f24f4d080aa8f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `733f400198df87c3af52e6b6dc7cdd0951ee021ed7e03d76bb14c3a1862d19b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `281a001c6b9c0dbc13101a032ff3389daab72f7af9831a27ad1b7501f2b53cd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3379d3ba4403d5220bd7a72f207c3376869e392681348eedabcfd0c858ce562`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1dca38914edb1040fc3254256e924c66aa2631dc37c311699a1d080b9991839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae693af3d8f06320ee7e7b4f4cfbac07b225277e99af3d8fc9016b8680acacce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `156ca95477997c91cb2bd2b0da6088e3804fde420d83ebd0cad229ff9d737bd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae5661850b43316d0af76989f4b1d18ee20009c6667243644606d3e996e67bcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec6050cd709f6b67cdec803e5e9ffa12fd9662fc691e85496b3de3592086f54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366b53857a145f94d337caec28ce61ec523686aec80e4b4caaec04a49dca6284`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42ab7ca668fc318863b5a3f84852dbcfef826f316caf3f3ec90aafb097ab8313`.

I checked evidence commit `d508653` against the private Go 1.27.0 helpers and their Lean counterparts. Sift-down first compares the available children and then compares the root with the selected child. The independent fixture compares (2,3) before (0,3), exposing a root-first mutant. The sole-child fixture makes only the root comparison. A panic before the root exchange leaves the backing untouched. The source and model keep changes inside the given subrange. The model carries the typed panic and trace while suppressing all later comparisons and writes.

My `go run ./difftest/slices/local-sorts` replay passed 12,963 boundary rows across the three pairs and 20,000 sampled rows per pair for each seed 17, 2718 and 65537 against the pinned private Go overlay and compiled Lean. The independent `go run ./difftest/slices/local-sorts/review` passed six literal fixtures, two per pair, and checked insertion rollback, sift comparison order and heap drain exchange mutations. [Independent control](../../../difftest/slices/local-sorts/review/main.go)

The native observations cover valid int64 subranges and representable heap indices, plus comparator scripts that may return inconsistent results or panic. Callback mutation, invalid bounds, signed index overflow, concurrent access, and other generic instantiations are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
