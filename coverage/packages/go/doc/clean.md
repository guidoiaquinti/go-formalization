# Independent review of `go/doc.clean`

**Verdict: FAITHFUL**

The pinned reader starts with a previous byte of space, maps CR and horizontal tab to space, writes each nonspace byte and at most one space per run, and removes a final space. Lean proves equivalence between that scan-and-trim model and a delayed-separator specification. The specification inserts a space only between nonempty runs of bytes outside the three-byte whitespace set. The native oracle independently splits on those three characters and rejoins the fields. LF and malformed UTF-8 bytes are preserved. Allocations are outside the claim. [Model](../../../../lean/GoLean/Go/Doc/ReaderHelpers.lean) · [Comparison](../../../../difftest/go/doc/reader-helpers/check.go)

The replay passed 61,555 byte strings on Go 1.27.0, darwin/arm64. It exhausted lengths zero to four over space, CR, TAB, LF, ASCII x and byte 255, and sampled 60,000 cases using PCG seed pairs (17,0), (103,0), and (2027,0).

The reviewer program ran 12 controls across all three reader helpers. Removing tab normalization from the actual Go source made the byte sequence TAB, x, TAB, y survive unchanged, where the expected output was x, space, y. The program checks the exact fixture failure and verifies that unmodified Go passes. [Control](controls/ReaderHelpers/main.go)

Run the control with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/go/doc/controls/ReaderHelpers/main.go`.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `be1034c50ea2d22f1eba935f23f8ae8f78804576c6033b2e8ec95e46efdc17b5`

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
