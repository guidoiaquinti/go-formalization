# Independent review of `runtime.funcInfo.srcFunc`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source returns the zero descriptor when its function pointer is absent. Otherwise it copies the module pointer, name offset, start line and function ID unchanged, including when the module pointer is nil. The two equations quantify over all projected fields. Native comparison exercises a linked descriptor and a bounded test-only descriptor with distinct module identities and signed metadata without interpreting any offsets. [Model](../../../lean/GoLean/Runtime/SourceFunctionDescriptor.lean) · [Comparison](../../../difftest/runtime/source-function-descriptor/check.go)

All 60,010 pinned Go and interpreted Lean cases and three independent model controls passed. Keeping the module pointer in a zero descriptor, requiring a module for a present function, swapping the signed fields and dropping the function ID each failed a registered proof. With proofs omitted for negative control, those mutations failed reviewer rows 1, 2, 2 and 2, respectively. [Reviewer control](../../../difftest/runtime/source-function-descriptor/review/main.go)

Evidence SHA-256: `1abc1a82f6fd62b4a7b1be26a9b3616c21dffdd5f9cecfec7b931134f09e5667`
