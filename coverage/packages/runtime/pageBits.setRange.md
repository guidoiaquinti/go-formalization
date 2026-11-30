# Independent review of `runtime.pageBits.setRange`

**Verdict: FAITHFUL**

Evidence SHA-256: `1c412fbf142d411d2b467e8190144846df0fbc7d2605b939b002061095d84ee0`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:30–51`. Sets a positive in-bounds half-open range. Literal endpoints exercise one bit at each side of an entire interior word, a two-bit boundary crossing, and the full chunk.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
