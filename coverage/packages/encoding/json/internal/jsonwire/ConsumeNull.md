# Independent review of `encoding/json/internal/jsonwire.ConsumeNull`

**Verdict: FAITHFUL**

Evidence SHA-256: `eb791c45a9bcd95b2cd3cade75b2a7b207e43a3d691e5b1ccc22187bae08b9f3`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/decode.go:43–51`. Consumes four bytes for a lowercase null prefix, including when the following byte is a letter.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
