# Independent review of `runtime.pallocBits.allocAll`

**Verdict: FAITHFUL**

Evidence SHA-256: `2c30820cd794429f916783c4cea22d0b66f14bc44f23fdb76f654bdb7923a4d7`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:348–350`. Marks every page allocated. Native replay observes all eight output words.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
