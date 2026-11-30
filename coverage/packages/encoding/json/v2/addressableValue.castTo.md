# Independent review of `encoding/json/v2.addressableValue.castTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `190195051c7ffc2b8e68eefe375b76859034610514b52d66a39632426fcdd2e2`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_funcs.go:401–410`. Uses the original value, address, or converted address based on target category. The native control mutates through all three forms and checks the original storage sees the write.

The focused Lean build and all 61,952 direct matrix cases passed on pinned darwin/arm64. Eight independent Lean literal rows rejected eight alternate receipts, and native controls checked pointer method sets, exact diagnostics, cast mutation propagation and addressable zero values. Reflection identities and method sets are projected from the finite catalog. [Independent control](../../../../../difftest/encoding/json/v2/cast-metadata/review/main.go)
