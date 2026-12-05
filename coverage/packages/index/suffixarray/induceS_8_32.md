# Independent review of `index/suffixarray.induceS_8_32`

**Verdict: FAITHFUL**

Reviewed author commit `00f00f2` against pinned Go 1.27.0. The right pass clears a negative entry before following its predecessor and scans backward so newly induced S-type positions are processed in order. The bucket cursor is stored when the symbol changes, so the final cached cursor need not appear in the bucket backing. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean matched the suffix-order and cursor oracle on 9,840 fixed and 60,000 generated cases, with seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent fixtures reject eight incorrect state observations and check prepared queues, sign markers, nil or cached frequency, last-cursor behavior, and spare backing. The scope covers valid prepared work for texts of length 2 to 44 with sufficient bucket storage. Substring induction and invalid work layouts remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-final/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-final/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceFinal.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-final/check.go)

Evidence SHA-256: `f2c263129696dd4e9d3cc8e239d9275e384c1575d5a408c85c6d8fbac39c126a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `133701f023666e3e197dc8b07d3f0cccf8c8f8ea12c66c4872fe2bbe53460fe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d6a0dd0a804aa1ed573b38435ccca24fcfd329b9f53bc984f028e8e4b59443`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21f183953ad9c6f5875510c2c6acddd22895f0395f4bac8c687637c788579687`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33ce68ccd235c77d28791f09deceec9ac3e2172e2c7c4b35adc8f95d07017018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b627bc1640bd0afac7dc953a60f8896c4cfe001b56e863b613695be35f2714`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b8bf3f040ec83a96a00a84867ea0dd2c06ee1b1283e51eed7608511a2417520`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The final right pass decodes negative work entries for byte symbols and induces predecessors from upper bucket cursors. Equal adjacent symbols use the non-strict comparison. The literal controls check final order, bucket transitions and frequency and spare backing, rejecting eight incorrect field expectations across both passes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,840 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8db306860a0e50ba4604da056cd55ec57d370f50a61f54502639138bc4534bbb`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
