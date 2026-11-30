# Independent review of `encoding/json/internal/jsonwire.HasSuffixByte`

**Verdict: FAITHFUL**

Evidence SHA-256: `433b5b76ac48aaf31ffa774a2635b5abde0a50bde648c730c234fbe63ae5a978`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/wire.go:47–50`. Only the final octet is considered. An empty input returns false even when checking for zero.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
