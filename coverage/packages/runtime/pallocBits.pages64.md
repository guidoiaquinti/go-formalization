# Independent review of `runtime.pallocBits.pages64`

**Verdict: FAITHFUL**

Evidence SHA-256: `6653b50ba6757b7faa5a83b12a33dd0cf56209cc1f328b30a03b72e2abca0312`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:370–372`. Returns the original word selected by its containing page. A nonaligned page index leaves the word unshifted.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
