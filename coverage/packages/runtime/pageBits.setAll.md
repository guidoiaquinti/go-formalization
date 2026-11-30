# Independent review of `runtime.pageBits.setAll`

**Verdict: FAITHFUL**

Evidence SHA-256: `34dd3620ad4e293488c5b361a7381520b41389874b2bf9c4918d009470a64ee6`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:54–58`. Sets every bit in all eight words. The complete outputs distinguish stopping one word early.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
