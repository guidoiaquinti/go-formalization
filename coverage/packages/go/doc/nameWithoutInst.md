# Independent review of `go/doc.nameWithoutInst`

**Verdict: FAITHFUL**

The independent reviewer checked that the model selects the first opening and last closing offsets, including when those offsets are reversed. The independently scanning oracle and literal controls distinguish stopping at the first closing bracket and preserve overlapping bytes. For example, A[B]C[D]E becomes AE and ]X[ becomes ]XX[.

On Go 1.27.0 darwin/arm64 the comparison passed all 125,805 cases, including all strings of length at most two, 12 additional boundaries and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0). All nine reviewer fixtures passed. [Model](../../../../lean/GoLean/Go/Doc/NameParts.lean) · [Comparison](../../../../difftest/go/doc/name-parts/check.go) · [Reviewer control](../../../../difftest/go/doc/name-parts/review/main.go)

Evidence SHA-256: `4685c68821a864c45c746758cc262615edae87339036c4e09cb2be4f7aa3990d`

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
