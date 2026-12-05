# Independent review of `index/suffixarray.induceS_8_64`

**Verdict: FAITHFUL**

Reviewed author commit `00f00f2` against pinned Go 1.27.0. The right pass clears a negative entry before following its predecessor and scans backward so newly induced S-type positions are processed in order. The bucket cursor is stored when the symbol changes, so the final cached cursor need not appear in the bucket backing. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean matched the suffix-order and cursor oracle on 9,840 fixed and 60,000 generated cases, with seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent fixtures reject eight incorrect state observations and check prepared queues, sign markers, nil or cached frequency, last-cursor behavior, and spare backing. The scope covers valid prepared work for texts of length 2 to 44 with sufficient bucket storage. Substring induction and invalid work layouts remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-final/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-final/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceFinal.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-final/check.go)

Evidence SHA-256: `b44be986b1f054453d5dba28f9039e09349d04cdd7ddec3972d323e6729e69a9`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8f1bbe7b55fe11f483da37b965012cf352c5325f85656a5f8322132687f66a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cedb50a9b04ac7dd759f712f747a928410bca4a7fde0b6eba525cc0a43894b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `161925a08bde055cb54a2c1625d67ed74c743780de75ae8318969edf7441afee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdd1b5eca6b23a1ce4be6c04e2814f1948908d693535a9b303291203ee01ccd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `393899a846c1fee4555541fada1b7c4bee4d1695d746f8df91240870da798082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b7ff64cbeec78634be88680428e2f543a49f13d7388a47d484a0fc4abeefabb`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The final right pass decodes negative work entries for byte symbols and induces predecessors from upper bucket cursors. Equal adjacent symbols use the non-strict comparison. The literal controls check final order, bucket transitions and frequency and spare backing, rejecting eight incorrect field expectations across both passes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,840 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `4ffb804f6a17592376e2a168ce9ad91fb9e424aecfda58e70319964390ffc0b7`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
