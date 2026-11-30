# Independent review of `runtime.pageBits.block64`

**Verdict: FAITHFUL**

Evidence SHA-256: `999b690b668cc46239093fbf6f2b64b99c23f17d5c86d350428c9380c5b002ce`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:20–23`. Returns the exact aligned sixty-four-bit word containing the requested in-bounds page, including a nonzero offset inside the word.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
