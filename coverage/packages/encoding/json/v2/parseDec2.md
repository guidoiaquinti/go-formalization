# Independent review of `encoding/json/v2.parseDec2`

**Verdict: FAITHFUL**

Evidence SHA-256: `a094dc557043073a7c599603640938c0bfa01b825c48256a159a535411a64543`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_time.go:790–795`. Reads the first two bytes with uint8 arithmetic and returns zero for a short input. Decimal-digit and sampled malformed-byte arithmetic are distinguished with explicit receipts.

On darwin/arm64, the focused Lean build and 62,200 native and Lean rows passed using seeds 17, 2718 and 65537. Eleven independent literal cases rejected eleven alternatives. [Independent control](../../../../../difftest/encoding/json/v2/time-lexical/review/main.go)
