# Independent review of `index/suffixarray.induceSubS_64`

**Verdict: FAITHFUL**

Reviewed author commit `fbac8a9` against pinned Go 1.27.0. The source clears consumed entries on the right-to-left walk. Negative markers compact LMS positions into the tail in insertion order appropriate to this traversal. A literal plateau exercises the strict comparison when inducing a predecessor. Both passes retain changed cursors at bucket switches without writing back the final cached cursor. The corresponding alternating-input theorem passed the scoped kernel audit.

Pinned Go and compiled Lean matched 2,697 fixed and 60,000 generated cases, using seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal fixtures reject eight incorrect state observations. They cover alternating and repeated symbols, marker clearing, multiple bucket switches, compaction order and all three frequency cache modes. The scope covers valid texts of length 5 to 44 with at least two LMS starts and prepared work arrays. Malformed states and final suffix induction remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-sub/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-sub/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceSub.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-sub/check.go)

Evidence SHA-256: `54a984cfcc5f3ac191af6345c26793297323046efb435a241149c6fcccb8214e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a5325a1d565b4faceb25f1a568f1b7480327cddfb235797f4e677af811735eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df81a7f63e4d9219ba2144ab83914e90d3835255248c2e2ec03a0e3fbf65fc9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5e0fde7772774c11cf134e7a4ad4c7627be1bb218ea9b269a10f4b12fd410f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8c66b711ed879cd03c619559f2a1913a0a873ecf71454c9bfbbe8c847c890c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `530bdb759e4877fc616f5b6060e384978ba765949fd7e877187c8a39134b5afc`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The substring right pass processes the work queue backward for int64 symbols, clears consumed entries and compacts decoded LMS starts into the tail. The alternating text [2,1,2,1,2] produces [0,0,0,3,1]. The literal control also checks visible bucket and frequency state and spare cells. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,697 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `4601d596659ebfcc49fa6fe5e1fbbcc814ddb7ae1461b1504cc2e60ab222a548`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
