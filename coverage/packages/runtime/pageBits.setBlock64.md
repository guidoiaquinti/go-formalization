# Independent review of `runtime.pageBits.setBlock64`

**Verdict: FAITHFUL**

Evidence SHA-256: `518ea58613c099ac0f3c4f0d4e56051ef6d91b466356ba75262c79df39e95dba`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:62–65`. ORs the entire mask into the selected aligned word. The literal mask is applied at a nonzero page offset and no adjacent word changes.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
