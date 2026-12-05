# Independent review of `go/doc.reader.isPredeclared`

**Verdict: FAITHFUL**

The pinned Go function requires both a name in its predeclared type table and a nil lookup result at that exact key in the reader's type map. I compared the pinned table to the Lean table. The theorem characterizes success as membership in the encoded table and absence of a nonnil matching entry. Go's map lookup supplies the modeled flag, with nil maps, absent entries, and explicit nil values equivalent for this purpose. The comparison uses the separate go/types universe as its expectation and distinguishes predeclared types from other universe names. The model assumes a nonnil reader. [Model](../../../../lean/GoLean/Go/Doc/ReaderHelpers.lean) · [Comparison](../../../../difftest/go/doc/reader-helpers/check.go)

The replay passed 60,196 cases on Go 1.27.0, darwin/arm64. This includes 196 fixed name and map-state combinations and 60,000 samples using PCG seed pairs (17,0), (103,0), and (2027,0).

The reviewer program ran 12 controls across all three reader helpers. Removing the local-type guard from the actual Go source made an existing nonnil entry for "int" return true instead of false. The program checks the exact fixture failure and verifies that unmodified Go passes. [Control](controls/ReaderHelpers/main.go)

Run the control with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/go/doc/controls/ReaderHelpers/main.go`.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `aa325d0b0525e276cbe07d7ee3daf7cdd1b93b00ff5479c22b106f2e9f4505b9`

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
