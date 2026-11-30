# Independent review of `encoding/json/internal/jsonwire.NeedEscape`

**Verdict: FAITHFUL**

Evidence SHA-256: `3648a0dc3c775731ef414c8c39a01359e0b12c7c8b02f87eb1ca01656fcf30f1`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/encode.go:35–54`. Scans through valid multibyte prefixes, escapes both JavaScript separators, the actual replacement rune and malformed UTF-8, and allows the neighboring U+2027.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
