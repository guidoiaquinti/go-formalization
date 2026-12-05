# Independent review of `index/suffixarray.induceSubS_8_32`

**Verdict: FAITHFUL**

Reviewed author commit `fbac8a9` against pinned Go 1.27.0. The source clears consumed entries on the right-to-left walk. Negative markers compact LMS positions into the tail in insertion order appropriate to this traversal. A literal plateau exercises the strict comparison when inducing a predecessor. Both passes retain changed cursors at bucket switches without writing back the final cached cursor. The corresponding alternating-input theorem passed the scoped kernel audit.

Pinned Go and compiled Lean matched 2,697 fixed and 60,000 generated cases, using seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal fixtures reject eight incorrect state observations. They cover alternating and repeated symbols, marker clearing, multiple bucket switches, compaction order and all three frequency cache modes. The scope covers valid texts of length 5 to 44 with at least two LMS starts and prepared work arrays. Malformed states and final suffix induction remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-sub/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-sub/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceSub.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-sub/check.go)

Evidence SHA-256: `4b8f1a446c3a7b5fc87177fe6ab505e8671f56c8a1835afe66f36c10d95b653c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f15fde8a400deed504f0674bf218c5c33f23e40c87792baec83c5f50a39a95bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2523baed033e4ab32d07e1c38b268099be1c63e5a32633fb323716264e39b9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b23483cb8174f72e0fb6f7e7c0b3d36337ba5b8abdffd6a279e7967232ab2ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d5c87d57ff0fa82fa5ec130c38c781d24e2387b0cf65eafc0c069c8db5d8fa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `677cb107fa62799546353c743960d484c3ae38775514c6a741397829abe01a5d`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The substring right pass processes the work queue backward for byte symbols, clears consumed entries and compacts decoded LMS starts into the tail. The alternating text [2,1,2,1,2] produces [0,0,0,3,1]. The literal control also checks visible bucket and frequency state and spare cells. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,697 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `19c13ca55d14ec43f37fa5a7de7380301e6a3c0b412ce4eb99a1640ec3abd9ad`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
