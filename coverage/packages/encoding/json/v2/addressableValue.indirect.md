# Independent review of `encoding/json/v2.addressableValue.indirect`

**Verdict: FAITHFUL**

Evidence SHA-256: `420295e5d2330f3feaf7199b0cd30c6c54c159315172c659889ba4e937415a84`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_default.go:1432–1443`. Dereferences one pointer with a cleared forced-address flag. The native controls separately check a nil pointer with allocation disabled, an unassignable nil pointer with allocation enabled, and a settable nil pointer whose newly allocated pointee is the original storage. Non-pointer views are preserved.

On pinned darwin/arm64, the focused Lean build and all 280 direct comparisons passed. Eight independent Lean literal checks rejected eight alternatives. Native witnesses checked pointer identity, mutation through returned fields, and the exact forced-address flag across each transition. [Independent control](../../../../../difftest/encoding/json/v2/indirect/review/main.go)
