# Independent review of `index/suffixarray.induceSubL_32`

**Verdict: FAITHFUL**

Reviewed author commit `fbac8a9` against pinned Go 1.27.0. The source clears positive work entries as they induce predecessors and turns negative queue markers into positive entries for the next pass. The native fixture leaves the leftmost LMS start out of the initial placement. Both passes retain changed cursors at bucket switches without writing back the final cached cursor. The corresponding alternating-input theorem passed the scoped kernel audit.

Pinned Go and compiled Lean matched 2,697 fixed and 60,000 generated cases, using seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal fixtures reject eight incorrect state observations. They cover alternating and repeated symbols, marker clearing, multiple bucket switches, compaction order and all three frequency cache modes. The scope covers valid texts of length 5 to 44 with at least two LMS starts and prepared work arrays. Malformed states and final suffix induction remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-sub/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-sub/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceSub.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-sub/check.go)

Evidence SHA-256: `6bfad8c1b40420778fd8f04baec2eac90a73701cb8edaf20b96439d7403de60a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80ab26e802355c99a0f154174a97dcb0c39073531d0ac00b939d0f71aafc4001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0aeee7d4957e06b2ef1e954c3baff3108e57885b526cfa1ac690d5990028b2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `707a7595d235bac95871d36b9433afc1c19ae32ab04dcfc359d75b736befde03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a04ca381f510eb3d60e4464427bf76aaca7de586595f271aa0193bbc80482202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4baf46054a751d3f96539ea18fd8b4998954d773fa047c6af20d5fdfd0b6e8d`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The substring left pass induces predecessors for int32 symbols from the lower bucket cursor. It clears consumed positive entries and unmarks negative entries for the next stage. For the alternating text [2,1,2,1,2], the literal control expects work [0,0,4,2,0] and checks bucket cursors and frequency backing in three cache modes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,697 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `d672b74babfc05e8746b2e6ae4cd6e4a7c1ea87ce4f5fbd3a8c3ea627b4276fa`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
