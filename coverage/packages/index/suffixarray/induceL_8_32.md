# Independent review of `index/suffixarray.induceL_8_32`

**Verdict: FAITHFUL**

Reviewed author commit `00f00f2` against pinned Go 1.27.0. The left pass seeds the last suffix as an L-type predecessor of the sentinel, follows positive queue entries and leaves sign markers where the right pass is needed. The bucket cursor is stored when the symbol changes, so the final cached cursor need not appear in the bucket backing. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean matched the suffix-order and cursor oracle on 9,840 fixed and 60,000 generated cases, with seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent fixtures reject eight incorrect state observations and check prepared queues, sign markers, nil or cached frequency, last-cursor behavior, and spare backing. The scope covers valid prepared work for texts of length 2 to 44 with sufficient bucket storage. Substring induction and invalid work layouts remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-final/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-final/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceFinal.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-final/check.go)

Evidence SHA-256: `47131741906a5745952a2f29b110c06f1d0e24cd371e8bbe5d47687970672626`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae442f8997660050005bbb9d8d9cf2cc43c3e7755af66984efa7451efa165aa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbc2fb0ae5389d135a4fd7cad91f1d84e7cea7d2a59685ca082d015c74078875`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f6fb93312b04e4f913afddfa540825fd3f07684178fc15acdd18803f37b040f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e9306941e6d38e526ad61a10af12bccbc1349fc01dda46e1d296d7588b55cef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8ad00e0acf1b68070c1ef26ce1f9475490ea9c932b2a1d2578e7a7c31fd8a39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2de3089b951a649cff941aabcdb8baf10d7707f97d6c9b1552b4071af111e5dc`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The final left pass seeds the last suffix and walks positive work entries for byte symbols, retaining established positions and flagging queued type transitions. The fixtures distinguish leaving the last suffix negative for [0,1] and check bucket cursors and cold-cache behavior. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,840 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `aab854ae72027139bbd4d13a9bedb5d6296f5df87551811cb547d9db25e2b5d6`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
