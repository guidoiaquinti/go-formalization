# Independent review of `unicode.ToUpper`

**Verdict: FAITHFUL**

The current proof establishes the exact result for every signed rune in the pinned default-table model. The source-shaped binary search returns the same result as a linear scan. Kernel-checked certificates establish the validity and disjoint order of the pinned ranges, and the proof associates a miss with the absence of a covering range. For an alternating span, the modeled low-bit selection equals the independent parity-based adjustment.

The wrapper theorem covers the return value, including the ASCII fast path where present and invalid selectors for `To`. The table is pinned to Go 1.27.0 and Unicode 17.0.0. The comparison exercises 63,308 runes per conversion, including 3,308 deterministic cases and all 2,989 mapped points, with PCG pairs (17,0), (103,0), and (2027,0). An independent Go-only table expansion also agreed on all 1,114,112 code-point slots, signed boundaries, and invalid selectors on Darwin arm64.

## Earlier review history

The lookup-correctness gap described below was closed by the current proof.

The pinned source and generated range tuples implement the ASCII fast path followed by the default Unicode case mapping. The Lean theorem checks ASCII behavior and representative alternating, digraph and supplementary mappings. The native control distinguishes titlecase digraphs from uppercase and checks unchanged invalid runes. Identity substitution for upper or lower and uppercase substitution for title disagree with the digraph expectations.

The direct Go 1.27.0 darwin/arm64 comparison passed 63,308 cases including every code point in the pinned case ranges and samples from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The scope is simple default rune conversion.

[Model](../../../lean/GoLean/Unicode/CaseConversion.lean) · [Comparison](../../../difftest/unicode/case-conversion/check.go) · [Control](../../../difftest/unicode/case-conversion/review/main.go)

All six registered Go–Lean comparisons and nine reviewer controls passed on pinned Go 1.27.0, darwin/arm64. The conversion differential covered 63,308 runes per selector, including 3,308 deterministic inputs and PCG seed pairs (17,0), (103,0), and (2027,0). The ASCII theorem covers that branch, but the registered non-ASCII theorem only specifies three concrete mappings. The claim needs a general theorem connecting the default lookup and upper-case conversion to the pinned ranges, including identity on every lookup miss.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `dad4e9bc2a64759729c987a9d7000a55dff794bde14388b80c3287a0405b9406`

Independent revalidation confirmed the proof gap described above.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
