# Independent review of `encoding/json/v2.castableTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `8e89826dde2f3f72eff1bd173e73e75924f38931f0e9d3824531ad15d53a9901`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_funcs.go:377–394`. Interfaces use the pointer method set, which can lose a method when the source is already a pointer. Pointer targets require exact unnamed pointer identity. Other targets require exact source identity.

The focused Lean build and all 61,952 direct matrix cases passed on pinned darwin/arm64. Eight independent Lean literal rows rejected eight alternate receipts, and native controls checked pointer method sets, exact diagnostics, cast mutation propagation and addressable zero values. Reflection identities and method sets are projected from the finite catalog. [Independent control](../../../../../difftest/encoding/json/v2/cast-metadata/review/main.go)
