# Independent review of `runtime.pallocBits.freeAll`

**Verdict: FAITHFUL**

Evidence SHA-256: `3616c5c7419c5704cbcaaf4ffe78ae4cd00c11fc1b8b5922fbc77396c7be3243`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:363–365`. Clears every page bit across all eight words.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
