# Independent review of `index/suffixarray.induceSubL_8_32`

**Verdict: FAITHFUL**

Reviewed author commit `fbac8a9` against pinned Go 1.27.0. The source clears positive work entries as they induce predecessors and turns negative queue markers into positive entries for the next pass. The native fixture leaves the leftmost LMS start out of the initial placement. Both passes retain changed cursors at bucket switches without writing back the final cached cursor. The corresponding alternating-input theorem passed the scoped kernel audit.

Pinned Go and compiled Lean matched 2,697 fixed and 60,000 generated cases, using seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal fixtures reject eight incorrect state observations. They cover alternating and repeated symbols, marker clearing, multiple bucket switches, compaction order and all three frequency cache modes. The scope covers valid texts of length 5 to 44 with at least two LMS starts and prepared work arrays. Malformed states and final suffix induction remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-sub/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-sub/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceSub.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-sub/check.go)

Evidence SHA-256: `0d8d710d7525139dd2848fdce859aa586e85414c6208b9e8d5965f00cebcc972`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `064d0685edd15c29ddcd64589944169fec8abc9c8132e8e83142a544f05ece90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `238ae1b6d79624fd05698771a86339271bac51189070deb2d8f0e9a3b115009e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `946573e72111dcb5ca5d6f9c50438cfd081bc5498962d0006f5ee8df892af261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f45def5b997d2d8714c75a131d33f00e013a33bbbc79f2f0325b701cc82b44c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66191501557bd29c4b4f435573d95ed0d9dc5a63702a5159c76d96029237f99e`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The substring left pass induces predecessors for byte symbols from the lower bucket cursor. It clears consumed positive entries and unmarks negative entries for the next stage. For the alternating text [2,1,2,1,2], the literal control expects work [0,0,4,2,0] and checks bucket cursors and frequency backing in three cache modes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,697 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `670bee8e1dd38d1ec0a38020d201e28ca3aedd285b99017efb179a3f22c48f8c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
