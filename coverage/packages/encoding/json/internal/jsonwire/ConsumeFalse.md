# Independent review of `encoding/json/internal/jsonwire.ConsumeFalse`

**Verdict: FAITHFUL**

Evidence SHA-256: `70bed4b6594c04d8fa605984bfcf8366702e878601f810e01ef802303fa5b121`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/decode.go:54–62`. Rejects a truncated prefix of four bytes and consumes five when the exact false prefix is followed by punctuation.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
