# Independent review of `encoding/json/internal/jsonwire.ConsumeSimpleString`

**Verdict: FAITHFUL**

Evidence SHA-256: `24f29249c572828717e58e69bd79fdd05e389bb7fffa89bd8c57f4e7536ec520`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/decode.go:97–111`. Accepts plain ASCII through the first closing quote and ignores later input. Rejects HTML-sensitive content such as less-than even though it is valid JSON string content.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
