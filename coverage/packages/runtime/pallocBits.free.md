# Independent review of `runtime.pallocBits.free`

**Verdict: FAITHFUL**

Evidence SHA-256: `9b5c0281adfacd7fa531e6bb0d0117f16ac1d3117d68b0cdd3f411b5e7cfc3ff`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:358–360`. Clears exactly the positive page extent, including an interior word and shared boundary words.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
