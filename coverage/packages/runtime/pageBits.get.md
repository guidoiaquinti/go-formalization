# Independent review of `runtime.pageBits.get`

**Verdict: FAITHFUL**

Evidence SHA-256: `a03e0fcdc1a3a7c6958c3fbae766a6bd4c626051c5cf6b7f7c7660f3685ce43c`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:15–18`. Selects the requested bit from its containing word and returns exactly zero or one.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
