# Independent review of `index/suffixarray.induceL_32`

**Verdict: FAITHFUL**

Reviewed author commit `00f00f2` against pinned Go 1.27.0. The left pass seeds the last suffix as an L-type predecessor of the sentinel, follows positive queue entries and leaves sign markers where the right pass is needed. The bucket cursor is stored when the symbol changes, so the final cached cursor need not appear in the bucket backing. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean matched the suffix-order and cursor oracle on 9,840 fixed and 60,000 generated cases, with seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent fixtures reject eight incorrect state observations and check prepared queues, sign markers, nil or cached frequency, last-cursor behavior, and spare backing. The scope covers valid prepared work for texts of length 2 to 44 with sufficient bucket storage. Substring induction and invalid work layouts remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-final/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-final/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceFinal.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-final/check.go)

Evidence SHA-256: `d4e89d18671149777f593486e931693f2fb05cd36a66ab787201bbd300e0bf27`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd831ffa0b165f30ff9c5988278457b938834d448cf03cb8f437ef33b33a1410`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45fdd5e35f1e4dcc3f39b3411f40847d9d4d45c076cc5a7b2dd4053242bfb7fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05a324bac9fdd0fdc1b171c8883fdf5d0af3fffaf2b66f51f17980997b17c1bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612b4b7c582942084a2b91b68dcd0991a9a80970b099dff481d17ecc2c535d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dccef75278d65bffc2b51a3495cb5943617ab42cd611ccd5301beb7dbf178984`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06df655f3b08aad5d8032cceabe9ed295b51955ac1a84d7add59f274d1cd0abd`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The final left pass seeds the last suffix and walks positive work entries for int32 symbols, retaining established positions and flagging queued type transitions. The fixtures distinguish leaving the last suffix negative for [0,1] and check bucket cursors and cold-cache behavior. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,840 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `bfad5585a2a4a0f5434f401b60775f054b9e8ec4e5a6adaf3d358c226e72d314`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
