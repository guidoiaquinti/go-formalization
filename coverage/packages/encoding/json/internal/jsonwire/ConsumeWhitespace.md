# Independent review of `encoding/json/internal/jsonwire.ConsumeWhitespace`

**Verdict: FAITHFUL**

Evidence SHA-256: `98a31520f91507bd82668d50c23932bba36de8d11479f4db05c6b451a1e25e17`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/decode.go:33–40`. Counts only the maximal four-octet JSON whitespace prefix. A vertical tab terminates the scan, even with additional bytes after it.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
