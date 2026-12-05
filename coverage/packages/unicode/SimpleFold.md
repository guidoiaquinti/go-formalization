# Independent review of `unicode.SimpleFold`

**Verdict: FAITHFUL**

The model uses the pinned half-open lower-bound search. The sorted-table proof establishes exact lookup on every special-orbit key and on every miss. The case conversion theorems establish the fallback and show identity outside the three table domains.

Kernel-checked certificates cover the ASCII table, the special orbit table, and every rune in a default case range. Together with the identity proof outside those tables, they establish that every modeled cycle returns to its start within four steps. At each member the successor is the least greater member, or the minimum at wraparound. Singleton and out-of-range identity follow. The members come from the pinned successor graph. The claim covers that graph and its ordering, with independent Unicode data outside scope.

The comparison passed 63,312 runes, including all 2,994 native nonidentity successors and PCG pairs (17,0), (103,0), and (2027,0), on Go 1.27.0, Darwin arm64. The independent control checks 16 successors. For example, reversing the Kelvin cycle disagrees with all three of its fixed successor expectations.

## Earlier review history

The general successor and identity proof gap described below was closed by the current proof.

The pinned source first preserves invalid runes, then checks the ASCII and special orbit tables, and falls back to the default lowercase or uppercase mapping. The independent native control checks 16 successors across ordinary and special cycles, identity exceptions, and out-of-range values. The proof distinguishes the Kelvin and titlecase cycles and verifies the default supplementary pair. Lean rejected returning the input instead of the next rune for a special orbit hit.

Go 1.27.0 darwin/arm64 and Lean agreed on 63,312 runes, including all 2,994 native nonidentity successors and samples using PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The comparison checks the default Unicode 17.0.0 simple fold relation.

[Model](../../../lean/GoLean/Unicode/SimpleFold.lean) · [Comparison](../../../difftest/unicode/simple-fold/check.go) · [Control](../../../difftest/unicode/simple-fold/review/main.go)

All six registered Go–Lean comparisons and nine reviewer controls passed on pinned Go 1.27.0, darwin/arm64. The differential covered 63,312 runes, including 3,312 deterministic cases and all 2,994 nonidentity successors, across PCG seeds 17, 103 and 2027, stream 0. The registered proofs establish out-of-range identity and selected orbits and pairs. The exact successor and wraparound on arbitrary orbits, and identity for all singleton orbits, remain unproved. The differential enumerates all nonidentity successors, while the Lean theorems cover only the selected instances.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `b47dc2ce9bd5cb7714e7d54731ee7ebb37c145c846edfe3a3fde95883f28716b`

Independent revalidation confirmed the proof gap described above.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
