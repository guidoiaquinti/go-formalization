# Independent review of `encoding/json/v2.castableToFromAny`

**Verdict: FAITHFUL**

Evidence SHA-256: `3fec7bf2da725c92db207993bbc392029e3a535a979b4f2fda8846ac904d3dee`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_funcs.go:414–421`. Searches the six recorded dynamic JSON source types. Native controls distinguish pointers to any and []any from a pointer to int or a named pointer.

The focused Lean build and all 61,952 direct matrix cases passed on pinned darwin/arm64. Eight independent Lean literal rows rejected eight alternate receipts, and native controls checked pointer method sets, exact diagnostics, cast mutation propagation and addressable zero values. Reflection identities and method sets are projected from the finite catalog. [Independent control](../../../../../difftest/encoding/json/v2/cast-metadata/review/main.go)
