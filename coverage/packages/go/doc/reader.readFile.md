# Independent review of `go/doc.reader.readFile`

**Verdict: FAITHFUL**

Evidence SHA-256: `077192d666c56572064bfa4225d66fbb8e1dc2693561d44f4bde0e047d49efd2`

The pinned source reads package documentation before dispatching declarations, reads notes last, and clears documentation and comments when PreserveAST is disabled. The model proves the dispatch order and file field preservation, the package documentation text result, and the per-import transfers for explicit, default, dot, and failed decoding cases. It projects import decoding and the nested value, type, and note delegates. The normal-return claim assumes an initialized reader and a nonnil file. [Model](../../../lean/GoLean/Go/Doc/ReadFile.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 21 fixed and 60,000 randomized profiles using PCG seeds 17, 2718, and 65537, stream 0. The independent control parses Go source and checks both PreserveAST settings, sticky ambiguity across repeated imports, dot and assumed package names, note collection, and the declaration and position associated with each type spec. Clearing the parenthesis position before delegation makes a parenthesized singleton reuse its original declaration and fails the control. [Comparison](../../../difftest/go/doc/read-file/check.go) · [Reviewer control](../../../difftest/go/doc/read-file/review/main.go)
