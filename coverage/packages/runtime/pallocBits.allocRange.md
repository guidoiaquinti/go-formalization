# Independent review of `runtime.pallocBits.allocRange`

**Verdict: FAITHFUL**

Evidence SHA-256: `9380d3ad866195d84b7c8b3f5b1b79e3a5ef211323d114fd4a4f37c02989ea40`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:343–345`. Allocates exactly the requested page range by setting the bitmap bits. Native replay invokes the wrapper directly and observes all eight resulting words.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
