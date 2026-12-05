# Independent review of `go/doc.exampleOutput`

**Verdict: FAITHFUL**

Evidence SHA-256: `2e2069f65824fa19ba8098d70e14da438e3f8b3107ccb5de591e6d91e78ab890`

Pinned Go tests the selected comment group's Text for an anchored case-insensitive marker. The Lean proofs characterize the exact suffix and flags for a selected group and the zero result when selection fails. The model delegates comment text and uses the existing lastComment model. Malformed endpoint dereferences and panic payload are outside scope.

The comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The reviewer control distinguishes choosing the first group, scanning beyond the first out-of-range group, and trimming a significant suffix tab and newline.

[Model](../../../../lean/GoLean/Go/Doc/ExampleOutput.lean) · [Comparison](../../../../difftest/go/doc/example-output/check.go) · [Control](../../../../difftest/go/doc/example-output/review/main.go)
