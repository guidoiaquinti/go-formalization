# Independent review of `go/doc.reader.isVisible`

**Verdict: FAITHFUL**

The pinned Go code tests the AllDecls bit or the token package's first-rune export predicate. AllDecls is the low bit, including for negative signed mode values, so parity is sufficient. Lean proves the modeled condition exactly and reuses the established first-rune export predicate. The sampled comparison computes the independent expectation from the Unicode uppercase-letter category and the raw Go mode, including signed extremes, malformed UTF-8, and titlecase letters. The model assumes a nonnil reader. [Model](../../../../lean/GoLean/Go/Doc/ReaderHelpers.lean) · [Comparison](../../../../difftest/go/doc/reader-helpers/check.go)

The replay passed 60,135 name and mode cases on Go 1.27.0, darwin/arm64. It included 135 fixed cases and 60,000 samples using PCG seed pairs (17,0), (103,0), and (2027,0).

The reviewer program ran 12 controls across all three reader helpers. Treating every nonzero mode as AllDecls in the actual Go source made mode 2 report lowercase "x" visible. The program checks the exact fixture failure and verifies that unmodified Go passes. [Control](controls/ReaderHelpers/main.go)

Run the control with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/go/doc/controls/ReaderHelpers/main.go`.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `630cf88827f476655415a282cc0514611d71733ae3dd8aa320d97243068e2cee`

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
