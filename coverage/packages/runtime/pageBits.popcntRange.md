# Independent review of `runtime.pageBits.popcntRange`

**Verdict: FAITHFUL**

Evidence SHA-256: `f25172059b28dba8559e267be5a11264815be234f0af01bf192eedc87f5643b8`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:106–130`. Counts the set bits in the exact in-bounds span. Literal receipts distinguish a full interior word, edge bits, an empty population and full bitmap count.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
