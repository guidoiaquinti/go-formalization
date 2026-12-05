# Independent review of `go/doc.removeStar`

**Verdict: FAITHFUL**

The independent reviewer checked that only the first ASCII star is removed and raw bytes are preserved. The control rejects removing all leading stars using **T, where Go returns *T.

On Go 1.27.0 darwin/arm64 the comparison passed all 125,805 cases, including all strings of length at most two, 12 additional boundaries and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0). All nine reviewer fixtures passed. [Model](../../../../lean/GoLean/Go/Doc/NameParts.lean) · [Comparison](../../../../difftest/go/doc/name-parts/check.go) · [Reviewer control](../../../../difftest/go/doc/name-parts/review/main.go)

Evidence SHA-256: `979d6fc8ba5c6ddcc50a0e06e6fac1b87c330021f47b092a1f5eab9dc3257bf7`

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
