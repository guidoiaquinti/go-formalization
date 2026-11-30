# Independent review of `runtime.pageBits.clearAll`

**Verdict: FAITHFUL**

Evidence SHA-256: `d03e40da5dd284e6353c9e84c7dc921912587c4506ade668fb9acb37b0ca87ec`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:94–98`. Zeros all eight words. The literal input leaves the final word nonzero before the operation.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
