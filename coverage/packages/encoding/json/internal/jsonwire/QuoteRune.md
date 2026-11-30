# Independent review of `encoding/json/internal/jsonwire.QuoteRune`

**Verdict: FAITHFUL**

Evidence SHA-256: `d2e636a0d98edea54b7c1d45bd34e0a92e9620ee6265372b8729f272d533cb75`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/wire.go:62–69`. Quotes the first rune and ignores following bytes. A malformed leading byte prints its exact hexadecimal escape, while a valid encoded replacement rune prints as that rune. The literals also distinguish an apostrophe, U+2028 and empty input.

The focused Lean build and 61,114 native and Lean rows matched on darwin/arm64. The independent control compared ten native and Lean literal rows, rejected ten alternatives, and checked exact slice origin and capacity for an empty prefix. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/diagnostics/review/main.go)
