# Independent review of `encoding/json/v2.addressableValue.fieldByIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `7b060cd5fdda8d5bd717db53658bdc3057abfaf5241a0dc9856b39ee44e3c63a`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_default.go:1421–1430`. Preserves the initial pointer on an empty path, returns a terminal pointer without dereferencing or allocating it, and traverses prior pointers one at a time. The independent test sets through both fresh and existing pointees, including an existing pointer field of an unaddressable struct.

On pinned darwin/arm64, the focused Lean build and all 280 direct comparisons passed. Eight independent Lean literal checks rejected eight alternatives. Native witnesses checked pointer identity, mutation through returned fields, and the exact forced-address flag across each transition. [Independent control](../../../../../difftest/encoding/json/v2/indirect/review/main.go)
