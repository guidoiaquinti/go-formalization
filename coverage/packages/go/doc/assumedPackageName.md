# Independent review of `go/doc.assumedPackageName`

**Verdict: FAITHFUL**

## Current revalidation

The exact comparison and reviewer controls passed on Go 1.27.0 darwin/arm64. The raw-byte claim and delegated proof scope continue to apply.

Evidence SHA-256: `b31c8d14b07a6df73a2f03786ce45de822050e0ec938c2925d85fdc4d3cdb963`


## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The recorded raw-byte scope and helper correspondence remain supported. Both comparisons and controls passed on the current tree.

Previous evidence digest `2fe90f59cd69ad0d082edb69fc7ce91ed4754bcab1da4824795885c7c7cae692`.


The independent reviewer checked that the function selects the basename, parses the signed native-width version suffix, finds the parent on the original path, strips one go- prefix, and cuts at the first disallowed rune. The theorem fixes that composition and byte cut. The Go comparison uses independent slash scanning, big.Int with native bounds, and rune classification. It passed 292 boundary profiles and 60,000 cases across PCG seed pairs (17, 0), (103, 0), and (2027, 0). The seven controls passed. Cleaning the path before selecting the parent changed exactly one result, pkg/go-name/v2/.

The comparison and control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=assumedPackageName`. [Model](../../../../lean/GoLean/Go/Doc/AssumedPackageName.lean) · [Comparison](../../../../difftest/go/doc/assumed-package-name/check.go) · [Reviewer control](../../../../difftest/go/doc/assumed-package-name/review/main.go)

Previous evidence digest `eb4b8a81c213649f0b1404f602aa8eb99f2b37322beb9d1a4f503d732fec4ff5`.

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
