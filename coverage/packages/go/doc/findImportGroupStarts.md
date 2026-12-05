# Independent review of `go/doc.findImportGroupStarts`

**Verdict: FAITHFUL**

Evidence SHA-256: `df5b8b5dcd88ff639c4839c69d5a75723021e82c053f70a9c2e78f2f4c1f63db`

Pinned Go sorts a copy, selects imports whose native signed gap from the previous effective end exceeds two, and uses a trailing comment end when present. The wrapper projects the chosen import positions into a nonnil slice. The Lean proofs describe the helper as adjacent-pair selection over the modeled sort and the wrapper as projection of those rows. AST accessors and pointer identities are projected and checked against pinned Go.

The exact comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The native control checked the original input order, imported pointer identity, and the nil versus nonnil empty slice distinction. Lowering the threshold to one or ignoring the first trailing comment added position 11 to the expected group starts [1, 17].

[Model](../../../../lean/GoLean/Go/Doc/ImportGroupStarts.lean) · [Comparison](../../../../difftest/go/doc/import-group-starts/check.go) · [Control](../../../../difftest/go/doc/import-group-starts/review/main.go)
