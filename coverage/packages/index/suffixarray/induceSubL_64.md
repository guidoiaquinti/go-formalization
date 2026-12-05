# Independent review of `index/suffixarray.induceSubL_64`

**Verdict: FAITHFUL**

Reviewed author commit `fbac8a9` against pinned Go 1.27.0. The source clears positive work entries as they induce predecessors and turns negative queue markers into positive entries for the next pass. The native fixture leaves the leftmost LMS start out of the initial placement. Both passes retain changed cursors at bucket switches without writing back the final cached cursor. The corresponding alternating-input theorem passed the scoped kernel audit.

Pinned Go and compiled Lean matched 2,697 fixed and 60,000 generated cases, using seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal fixtures reject eight incorrect state observations. They cover alternating and repeated symbols, marker clearing, multiple bucket switches, compaction order and all three frequency cache modes. The scope covers valid texts of length 5 to 44 with at least two LMS starts and prepared work arrays. Malformed states and final suffix induction remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-sub/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-sub/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceSub.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-sub/check.go)

Evidence SHA-256: `47b588062b768d3ef5eb39f4729c29a4b668bb681e46021ae7a2c61223868b53`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de8c2361d30c5334084073a2451d9e756b0fc867bc7d26925e4a369558da0751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `041c6fa4905fb614741d7c94fe7be3ddcc1678a60eb394c20f6ef3bd7ced1516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec98a7e5d8acec4a4171d3bcf5a0f1898d49a6e562747928c60534f10ed6621c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96eca6ffd1d23b3fb570e017ee6e4e3dcc055e8152574f2308d4f17deca68c12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8631c5b67a12cf82be3c7e0828e6c1dffb4270138872534682d6b6639dafc72`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The substring left pass induces predecessors for int64 symbols from the lower bucket cursor. It clears consumed positive entries and unmarks negative entries for the next stage. For the alternating text [2,1,2,1,2], the literal control expects work [0,0,4,2,0] and checks bucket cursors and frequency backing in three cache modes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,697 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ebdee858039066f1b1aff57424e0593eadc7489b0d45074ef54b9113731f9d63`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
