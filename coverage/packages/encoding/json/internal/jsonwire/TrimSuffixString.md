# Independent review of `encoding/json/internal/jsonwire.TrimSuffixString`

**Verdict: FAITHFUL**

Evidence SHA-256: `494c11b76cf50124ed7e9ac7382366b425aa69a2c3e043982c855a269e02d82b`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/wire.go:32–44`. Backtracks from a valid trailing JSON string and keeps the prefix before its opening quote for the documented fixture prefixes. Literal cases include an escaped quote and doubled backslash. The native probe checks exact original storage for an empty result.

The focused Lean build and 61,114 native and Lean rows matched on darwin/arm64. The independent control compared ten native and Lean literal rows, rejected ten alternatives, and checked exact slice origin and capacity for an empty prefix. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/diagnostics/review/main.go)
