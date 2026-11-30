# Independent review of `runtime.pageBits.clearBlock64`

**Verdict: FAITHFUL**

Evidence SHA-256: `96c47cab39947980dace7f662c545694f7a0eb0caaa6269fba2c4fbaea672a09`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:100–103`. Clears exactly the mask bits in the selected aligned word, including at the final page index. A zero mask preserves the full bitmap.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
