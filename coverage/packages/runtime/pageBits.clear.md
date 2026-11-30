# Independent review of `runtime.pageBits.clear`

**Verdict: FAITHFUL**

Evidence SHA-256: `6301f431016ebf5d29323ffad27f18adb794f59380f7671bf90759d0367d8918`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:67–70`. Clears only the requested bit, including the high bit of a word with unrelated bits set.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
