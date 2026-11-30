# Independent review of `runtime.pageBits.set`

**Verdict: FAITHFUL**

Evidence SHA-256: `6655b8cf289d157b8be4c313c1d1123be0db4a92e8bfc79dd91e9ccc9d1d1542`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:25–28`. Sets only the requested bit. The independent cases verify a word boundary and the final valid page.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
