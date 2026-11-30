# Independent review of `encoding/json/internal/jsonwire.ConsumeLiteral`

**Verdict: FAITHFUL**

Evidence SHA-256: `ebfbe88f84448fc2b98368c17df83abe74e3be7dc3f6e36f0886438be9b6d524`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/decode.go:76–88`. Returns the matched byte count before the first mismatch, or unexpected EOF for a short matching prefix. The literal UTF-8 mismatch occurs at byte one within two different encoded runes and verifies that the expected unit is the literal byte converted into a rune.

The focused Lean build and 61,114 native and Lean rows matched on darwin/arm64. The independent control compared ten native and Lean literal rows, rejected ten alternatives, and checked exact slice origin and capacity for an empty prefix. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/diagnostics/review/main.go)
