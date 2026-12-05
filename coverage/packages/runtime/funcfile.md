# Independent review of `runtime.funcfile`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source returns a question mark for missing function metadata or the reserved all-ones offset. It indexes the offset table at the compilation-unit base plus the file index and reads the bytes from the selected offset up to the first NUL. The theorem covers arbitrary in-scope indexed entries and valid terminated names. The native fixture uses detached bounded metadata. Invalid or overflowing indices, string backing aliasing, and metadata construction remain outside scope. [Model](../../../lean/GoLean/Runtime/FunctionFile.lean) · [Comparison](../../../difftest/runtime/function-file/check.go)

All 60,004 pinned Go and interpreted Lean cases and five independent model controls passed. Ignoring the compilation-unit base, returning empty for the sentinel, treating zero as reserved, and skipping NUL bytes instead of stopping at the first one each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 4, 2, 3 and 3, respectively. [Reviewer control](../../../difftest/runtime/function-file/review/main.go)

Evidence SHA-256: `47eeb24d623b3628477672f74190aec3ac6e17244db46da541b7d49bcfd1bd88`
