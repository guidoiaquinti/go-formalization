# Independent review of `go/doc.reader.readPackage`

**Verdict: FAITHFUL**

Evidence SHA-256: `9439f5d557d11b142ca64d9db4981da9ba50625118b1662c97da03b4e573faa9`

The pinned source initializes reader maps, sorts filenames, optionally filters each file before reading it, removes empty import bindings, and then processes function declarations. The Lean proofs characterize filename order and the first-pass schedule, the projected import reset and filtering, and the function calls within each retained file. Cross-file order for the function pass is unspecified. The native fixture checks type, function and note map resets, which the model projects away. [Model](../../../lean/GoLean/Go/Doc/ReadPackage.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 14 fixed and 60,000 randomized profiles using PCG seeds 17, 2718, and 65537, stream 0. An independent native control parses two files, observes their sorted documentation order, confirms stale map entries are removed, and checks both export filtering and deletion of an ambiguous import alias. Forcing AllDecls causes hidden declarations to survive and fails the control. [Comparison](../../../difftest/go/doc/read-package/check.go) · [Reviewer control](../../../difftest/go/doc/read-package/review/main.go)
