# Independent review of `encoding/json/v2.implementsAny`

**Verdict: FAITHFUL**

Evidence SHA-256: `9af33c68c67dd5245b017b009951d513cf851ce5b85b99198d613d76957de80e`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_methods.go:400–407`. Uses the implementation result with an empty, all-nonmatching or later-matching list. Distinguishes method satisfaction from castability.

The focused Lean build and all 61,952 direct matrix cases passed on pinned darwin/arm64. Eight independent Lean literal rows rejected eight alternate receipts, and native controls checked pointer method sets, exact diagnostics, cast mutation propagation and addressable zero values. Reflection identities and method sets are projected from the finite catalog. [Independent control](../../../../../difftest/encoding/json/v2/cast-metadata/review/main.go)
