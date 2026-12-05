# Independent review of `runtime.printslice`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source prints the decimal length and capacity as `[length/capacity]`, followed immediately by the backing pointer through `printpointer`. The theorem specifies the entire ordered output for supplied slice metadata and unsigned native pointer carrier, preserving the delegated hexadecimal width. The native fixtures use genuine byte slices on darwin/arm64. The pointer formatter's normal output supports widths through 98, and the 32-bit carrier is checked on the model side only. [Model](../../../lean/GoLean/Runtime/PrintSlice.lean) · [Comparison](../../../difftest/runtime/print-slice/check.go)

All 60,140 differential rows and five independent model rows passed. Replacing capacity with length, changing the delimiter, forcing pointer width zero, and reducing the pointer carrier to its low 32 bits each failed the registered theorem. With proofs omitted for negative control, those mutations failed reviewer rows 2, 1, 2 and 3. [Reviewer control](../../../difftest/runtime/print-slice/review/main.go)

Evidence SHA-256: `bf1efd4eef8538a9f551d7ba935ddbabd626b5830fdecfc02c3bd20ea4f44644`
