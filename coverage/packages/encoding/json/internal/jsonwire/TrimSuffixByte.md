# Independent review of `encoding/json/internal/jsonwire.TrimSuffixByte`

**Verdict: FAITHFUL**

Evidence SHA-256: `085df4a7142016a2db935b775e5a1d668d2bff0c37ff3b5bbaaa77862c70cdd1`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/wire.go:53–61`. Removes exactly one matching trailing octet. An interior match cannot change the slice. Direct checks verify retained storage even when the sole octet is removed.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
