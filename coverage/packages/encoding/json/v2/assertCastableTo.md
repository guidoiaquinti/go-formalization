# Independent review of `encoding/json/v2.assertCastableTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `3f43e81e0c0960af2717fc86efe6da350755a49fe1a2e0558453a92c0d07381d`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_funcs.go:348–371`. Interface and unnamed pointer targets are accepted in both modes. The native control compares the complete distinct panic strings for an ordinary unmarshal target and a named pointer marshal target.

The focused Lean build and all 61,952 direct matrix cases passed on pinned darwin/arm64. Eight independent Lean literal rows rejected eight alternate receipts, and native controls checked pointer method sets, exact diagnostics, cast mutation propagation and addressable zero values. Reflection identities and method sets are projected from the finite catalog. [Independent control](../../../../../difftest/encoding/json/v2/cast-metadata/review/main.go)
