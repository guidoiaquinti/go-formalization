# Independent review of `index/suffixarray.induceL_8_64`

**Verdict: FAITHFUL**

Reviewed author commit `00f00f2` against pinned Go 1.27.0. The left pass seeds the last suffix as an L-type predecessor of the sentinel, follows positive queue entries and leaves sign markers where the right pass is needed. The bucket cursor is stored when the symbol changes, so the final cached cursor need not appear in the bucket backing. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean matched the suffix-order and cursor oracle on 9,840 fixed and 60,000 generated cases, with seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent fixtures reject eight incorrect state observations and check prepared queues, sign markers, nil or cached frequency, last-cursor behavior, and spare backing. The scope covers valid prepared work for texts of length 2 to 44 with sufficient bucket storage. Substring induction and invalid work layouts remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-final/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-final/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceFinal.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-final/check.go)

Evidence SHA-256: `75401fe19bccd355430cd92924925dc1d05c8f1ec0c0f3f935dc1b716fb8663b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `125f8a79a756296d6a26aa0301fc3367e237cd1117fa98bc02d40fc1ea5eef17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `340b96ea59460d92c08749d3936bc572d4936c219c64f7dd47e517fb9296c52c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccaf529cc934eb44ff78ff50c0098100de71f379b3fdfb7c1fa34a1650d82ad8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2bd282433be7c4e855e7843c69c8c1360bad49ac240f66248dc4f7d64514de0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f36dd7017bf5a73d646177871d2358519361290907716fe15708bb89b57bc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2d8d7a964ed26e555516c139d18b43b632ebb0aaf25879f954cc179382e2d7f`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The final left pass seeds the last suffix and walks positive work entries for byte symbols, retaining established positions and flagging queued type transitions. The fixtures distinguish leaving the last suffix negative for [0,1] and check bucket cursors and cold-cache behavior. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,840 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `7c18d38fbb382b33c9fea69366ae71325ad7f6a41f43ad047646cf7a1cb27331`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
