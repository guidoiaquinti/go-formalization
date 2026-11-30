# Independent review of `encoding/json/v2.leavePointer`

**Verdict: FAITHFUL**

Evidence SHA-256: `1a2b53e0af41c257d2970c8959ecea66a0b1a386b7b0cc7513fe21430618471f`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_default.go:73–76`. Removes exactly the full tuple from the existing map without changing nilness. Exact native membership checks cover absent deletion and revisiting a deleted key while maintaining distinct length, type and nil-value keys.

On pinned darwin/arm64, all 10,976 direct Go and Lean matrix rows passed. The independent control verified exact native key membership and eight Lean literals, rejecting eight alternative receipts. [Independent control](../../../../../difftest/encoding/json/v2/pointer-tracking/review/main.go)
