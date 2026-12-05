# Independent review of `runtime.funcpkgpath`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 function normalizes a symbol name and scans backward to the last slash, then forward to the first dot. Its backward loop stops at byte zero, which also handles a slash at byte zero. A missing dot returns the entire name. The model's three equations cover empty names, slash-free names, and a final-slash decomposition. The model takes normalized names as input. For an empty name the Go source reaches a bounds check at index −1. The passing native replay uses genuine nonempty function descriptors and does not exercise process termination. [Model](../../../lean/GoLean/Runtime/FunctionPackagePath.lean) · [Comparison](../../../difftest/runtime/function-package-path/check.go)

All 12 pinned native and interpreted Lean cases and five independent model controls passed. The controls include dotted prefix components, no final dot, a leading slash and an empty name. Treating an empty name as successful, starting the dot scan at zero regardless of slash, and ignoring the dot each failed a registered proof. With proofs omitted for negative control, those mutations failed reviewer rows 1, 3 and 2. [Reviewer control](../../../difftest/runtime/function-package-path/review/main.go)

Evidence SHA-256: `d1dedee8f7782ac091397ed35b98b09802957165c13a83f03876fd6590af90f0`
