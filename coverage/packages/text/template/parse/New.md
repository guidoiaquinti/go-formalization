# Independent review of `text/template/parse.New`

**Verdict: FAITHFUL**

Evidence SHA-256: `37333f59591f7d1e470fa7eb50302095579d0918eeaea42976f1f0500e2ad3d7`

Pinned Go constructs a fresh tree with the exact name and variadic function-map slice. The Lean proofs cover all remaining zero fields and distinct identities for successive allocations. The native comparison checks slice nilness, length, capacity, and live backing and map identities.

The comparison passed 51,036 profiles on Go 1.27.0, Darwin arm64, including 36 fixed cases and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The native reviewer control checked a zero-length, positive-capacity backing array and rejected copying it. Function-map contents, zero-capacity backing identity, and parsing behavior are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/NewTree.lean) · [Comparison](../../../../../difftest/text/template/parse/new-tree/check.go) · [Control](../../../../../difftest/text/template/parse/new-tree/review/main.go)
