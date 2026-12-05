# Independent review of `go/doc.stripOutputComment`

**Verdict: FAITHFUL**

Evidence SHA-256: `a543f333c912af10d9cb7d65248208c7708924dce27a8003b31488d450a556f1`

Pinned Go returns the original operands when the selected group lacks a recognized output marker. When it matches, Go makes a new block that shares the original statement slice, sets the right brace to the removed group's position, and copies surviving comment pointers into a fresh exact-length slice. The Lean proofs characterize those branches and selected text failure. AST accesses and pointer identities are projected.

The comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The native reviewer control checked brace relocation and both storage identities. It rejected deleting from the caller's backing array. Malformed endpoint dereferences and panic details are outside the claim.

[Model](../../../../lean/GoLean/Go/Doc/StripOutputComment.lean) · [Comparison](../../../../difftest/go/doc/strip-output-comment/check.go) · [Control](../../../../difftest/go/doc/strip-output-comment/review/main.go)
