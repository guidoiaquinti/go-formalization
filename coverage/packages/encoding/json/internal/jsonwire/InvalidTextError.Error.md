# Independent review of `encoding/json/internal/jsonwire.InvalidTextError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `727059a16b5d4eed98c5f6d1d9d4f9b70da8b3d486b2e170dc6c1aa229c21279`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/wire.go:147–162`. Tests the rune-count branch before quoted or backtick formatting, including a valid replacement rune. The control checks Unicode whitespace and invalid byte string escapes, and verifies that precisely one final ASCII space is removed from the location.

The focused Lean build and 61,114 native and Lean rows matched on darwin/arm64. The independent control compared ten native and Lean literal rows, rejected ten alternatives, and checked exact slice origin and capacity for an empty prefix. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/diagnostics/review/main.go)
