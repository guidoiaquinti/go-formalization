# Independent review of `index/suffixarray.induceSubL_8_64`

**Verdict: FAITHFUL**

Reviewed author commit `fbac8a9` against pinned Go 1.27.0. The source clears positive work entries as they induce predecessors and turns negative queue markers into positive entries for the next pass. The native fixture leaves the leftmost LMS start out of the initial placement. Both passes retain changed cursors at bucket switches without writing back the final cached cursor. The corresponding alternating-input theorem passed the scoped kernel audit.

Pinned Go and compiled Lean matched 2,697 fixed and 60,000 generated cases, using seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal fixtures reject eight incorrect state observations. They cover alternating and repeated symbols, marker clearing, multiple bucket switches, compaction order and all three frequency cache modes. The scope covers valid texts of length 5 to 44 with at least two LMS starts and prepared work arrays. Malformed states and final suffix induction remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-sub/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-sub/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceSub.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-sub/check.go)

Evidence SHA-256: `35740a19c29c2f952a839f5ce306ae7e818b03132cdfdcb0e323f189050101d6`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2bafee233dbfea221f1929db1d238182157afefbfe6ffe0ae4b2e298466382a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ab22385b2d576b425a26baec7b8b793fdbc5fb6a9829027fa8a8ed04430e16d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `807822c5544851f6df16f49bcfaf10ba5b468f11a74eb2224aca6078f7b629f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bb831d8fcafb235a56a4febf080c5a3780c4ab6e01dc41637a4585517492ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fd2c3632ea4fc372a8ee83d7242e1d47faee9455000e612aa739770f8980c1a`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The substring left pass induces predecessors for byte symbols from the lower bucket cursor. It clears consumed positive entries and unmarks negative entries for the next stage. For the alternating text [2,1,2,1,2], the literal control expects work [0,0,4,2,0] and checks bucket cursors and frequency backing in three cache modes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,697 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `4af14a7cec333151ad051ea80b1397ca335139bc333fc920b107ca99c860600e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
