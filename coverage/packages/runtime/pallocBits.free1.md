# Independent review of `runtime.pallocBits.free1`

**Verdict: FAITHFUL**

Evidence SHA-256: `efbb56a08f0e86674a6a9cbe2636185aca3f1a0a4ebdb8d8a0b4a2e57b2f4299`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:353–355`. Clears a single allocated page bit. Literal results distinguish this call from clearing a range at the same start.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
