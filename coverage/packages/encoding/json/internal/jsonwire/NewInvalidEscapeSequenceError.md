# Independent review of `encoding/json/internal/jsonwire.NewInvalidEscapeSequenceError`

**Verdict: FAITHFUL**

Evidence SHA-256: `55e5447cba1a9d54a367173f8c757bb40d7690f35fcdfe8f0ee68e9e0e96434b`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/wire.go:134–140`. Chooses the escape sequence label at six bytes and surrogate pair at seven. Keeps the exact raw supplied bytes and uses the fixed in-string location. Both generic instantiations are observed.

The focused Lean build and 61,114 native and Lean rows matched on darwin/arm64. The independent control compared ten native and Lean literal rows, rejected ten alternatives, and checked exact slice origin and capacity for an empty prefix. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/diagnostics/review/main.go)
