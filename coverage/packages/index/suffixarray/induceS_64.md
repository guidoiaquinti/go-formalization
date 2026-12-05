# Independent review of `index/suffixarray.induceS_64`

**Verdict: FAITHFUL**

Reviewed author commit `00f00f2` against pinned Go 1.27.0. The right pass clears a negative entry before following its predecessor and scans backward so newly induced S-type positions are processed in order. The bucket cursor is stored when the symbol changes, so the final cached cursor need not appear in the bucket backing. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean matched the suffix-order and cursor oracle on 9,840 fixed and 60,000 generated cases, with seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent fixtures reject eight incorrect state observations and check prepared queues, sign markers, nil or cached frequency, last-cursor behavior, and spare backing. The scope covers valid prepared work for texts of length 2 to 44 with sufficient bucket storage. Substring induction and invalid work layouts remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-final/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-final/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceFinal.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-final/check.go)

Evidence SHA-256: `369e7074645986c03810254b474fa45bc5d2366a557366c21c146a0ed222d7a1`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d21a888cc63d59d5867549b29ffe812697b11a0b2e5baf3406cbe92058c9226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `651f933b851dcef1488bdcee241c05cead92eba56b07676b637a2d975b3c390c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36000f0bc518cba2535a670fc219b0f72f2d751041f3257e3ac4ddde65fe1667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ee45a699f0a6daec1145e60570b1df5405cc96d201d95b6c0d5288724b7fb90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcd5aa3d446127d4d07781bfed4943ac980585284e9fb94913fb3a6f32ca8ea6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26bf516a30e11732f217e7c6bb6eb6798269bb4e6df228773da5a3cd997e79b6`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The final right pass decodes negative work entries for int64 symbols and induces predecessors from upper bucket cursors. Equal adjacent symbols use the non-strict comparison. The literal controls check final order, bucket transitions and frequency and spare backing, rejecting eight incorrect field expectations across both passes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,840 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `0fb79fcb33e827d44e07e97690faa31d9558cb881bc8cc59ff20a7d298bf3c25`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
