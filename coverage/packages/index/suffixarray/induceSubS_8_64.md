# Independent review of `index/suffixarray.induceSubS_8_64`

**Verdict: FAITHFUL**

Reviewed author commit `fbac8a9` against pinned Go 1.27.0. The source clears consumed entries on the right-to-left walk. Negative markers compact LMS positions into the tail in insertion order appropriate to this traversal. A literal plateau exercises the strict comparison when inducing a predecessor. Both passes retain changed cursors at bucket switches without writing back the final cached cursor. The corresponding alternating-input theorem passed the scoped kernel audit.

Pinned Go and compiled Lean matched 2,697 fixed and 60,000 generated cases, using seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal fixtures reject eight incorrect state observations. They cover alternating and repeated symbols, marker clearing, multiple bucket switches, compaction order and all three frequency cache modes. The scope covers valid texts of length 5 to 44 with at least two LMS starts and prepared work arrays. Malformed states and final suffix induction remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-sub/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-sub/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceSub.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-sub/check.go)

Evidence SHA-256: `0f85f3c6d03acfc607a8adc267da444cadfd0ad32aced7f40771c16409af43d4`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87e2f855d1174673f889f0f1334038697907225a7ef7e910bac226bd0e5bcb8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb7c63009a0babb9998bc55fe09632f6a85cc6335874f3741c5a9e2fe0d058e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2be2d8f2d75786485105e138dbb03da0544495f4a2c549f1952c4a6bb1bb45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `062174ee50b45709936def8e2345e530e176ae0539da39ddf333a22aa72d8449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96fbce2c1188a39645c6711440bdfe41bcfc6e9785c3162d6eee84fc19e94245`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The substring right pass processes the work queue backward for byte symbols, clears consumed entries and compacts decoded LMS starts into the tail. The alternating text [2,1,2,1,2] produces [0,0,0,3,1]. The literal control also checks visible bucket and frequency state and spare cells. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,697 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `900ece38bbd3d5dc0859ddfd355aa373dff7aa953afff608f59a878d5b170c8f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
