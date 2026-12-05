# Independent review of `runtime.printpointer`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 wrapper converts a pointer to `uintptr`, then zero-extends to `uint64` and delegates to `printhex`. The model uses the unsigned value of a native-width carrier, preserves the minimum width and specifies the entire output through the lowercase digit formatter with the mandatory prefix. Normal output assumes a minimum width at most 98 so the prefix fits the fixed buffer. The scoped comparison exercises real pointers on darwin/arm64. The 32-bit carrier is checked on the model side only. [Model](../../../lean/GoLean/Runtime/PrintPointer.lean) · [Comparison](../../../difftest/runtime/print-pointer/check.go)

All 60,140 pinned differential rows and five independent model rows passed. The review cases include a nil carrier, lowercase letters with padding, 32-bit maximum, the 64-bit high bit and the 98-digit width boundary. Dropping the prefix, forcing width zero and reducing the carrier modulo 2³² each failed the registered full-output equation. With the proofs omitted for negative control, those mutations failed reviewer rows 1, 2 and 3. [Reviewer control](../../../difftest/runtime/print-pointer/review/main.go)

Evidence SHA-256: `8687064e8a6e6dd66ea2c3052e85b8709bef37f208f0f55a403581761c279694`
