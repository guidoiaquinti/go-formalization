# Independent review of `encoding/json/v2.implements`

**Verdict: FAITHFUL**

Evidence SHA-256: `1ea41839bca8ecd2c0fa86b9f5bdab888321c2dbe5af8d95642744df257912f8`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_methods.go:413–422`. Prefers the original type’s method set to its pointer method set. Native tests distinguish value implementation from pointer-only implementation and confirm the exact two-boolean result.

The focused Lean build and all 61,952 direct matrix cases passed on pinned darwin/arm64. Eight independent Lean literal rows rejected eight alternate receipts, and native controls checked pointer method sets, exact diagnostics, cast mutation propagation and addressable zero values. Reflection identities and method sets are projected from the finite catalog. [Independent control](../../../../../difftest/encoding/json/v2/cast-metadata/review/main.go)
