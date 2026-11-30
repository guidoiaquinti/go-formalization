# Independent review of `encoding/json/internal/jsonwire.NewInvalidCharacterError`

**Verdict: FAITHFUL**

Evidence SHA-256: `d88b56bd445673508a4bfe5bc4d7f3e46bc0c81e4d7efe5a854d545b177f1cf4`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/wire.go:129–132`. Stores exactly the first decoded width from the original byte sequence and preserves the provided location. Native string and byte instantiations agree, including malformed leading bytes, empty input and a two-byte rune with following data.

The focused Lean build and 61,114 native and Lean rows matched on darwin/arm64. The independent control compared ten native and Lean literal rows, rejected ten alternatives, and checked exact slice origin and capacity for an empty prefix. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/diagnostics/review/main.go)
