# Independent review of `runtime.funcInfo.valid`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 predicate returns whether the function pointer is nonnil. The module pointer does not contribute to the answer, and neither referent is dereferenced. The model's theorem determines the Boolean output for the entire two-field presence domain. Native fixtures use genuine nonnil metadata pointers alongside nil values. [Model](../../../lean/GoLean/Runtime/FunctionInfoValid.lean) · [Comparison](../../../difftest/runtime/function-info-valid/check.go)

All four pinned Go and interpreted Lean cases passed. The independent control checks each against a literal expected answer, since the binary comparison alone would accept a shared wrong answer. Requiring both pointers, accepting either pointer, and inverting the function-pointer predicate each failed the registered proof and, with the proof omitted for negative control, reviewer rows 3, 2 and 1 respectively. [Reviewer control](../../../difftest/runtime/function-info-valid/review/main.go)

Evidence SHA-256: `07d040fd13bc444d650c9d27ff19539637ae5dbe5cb323eaee988fbceb86a699`
