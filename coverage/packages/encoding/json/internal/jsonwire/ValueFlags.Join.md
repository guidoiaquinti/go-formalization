# Independent review of `encoding/json/internal/jsonwire.ValueFlags.Join`

**Verdict: FAITHFUL**

Evidence SHA-256: `530f4b199398e35cd962cca9773f58d2258c334e17756384cf9c656f3f6b5910`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/decode.go:28`. Unions the incoming bits into the current word and preserves unrelated old bits. The chosen old and incoming values are disjoint.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
