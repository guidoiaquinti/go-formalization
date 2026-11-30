# Independent review of `encoding/json/v2.consumeSign`

**Verdict: FAITHFUL**

Evidence SHA-256: `88e25038cdfdbcec0ac9dd1d34d5b95dc57c19cc59f41c5a7a4b520902754d5f`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal_time.go:765–774`. Always consumes a leading minus and reports negative. Its plus branch requires permission and always reports a nonnegative result. A paired literal uses the same bytes with both permission settings.

On darwin/arm64, the focused Lean build and 62,200 native and Lean rows passed using seeds 17, 2718 and 65537. Eleven independent literal cases rejected eleven alternatives. [Independent control](../../../../../difftest/encoding/json/v2/time-lexical/review/main.go)
