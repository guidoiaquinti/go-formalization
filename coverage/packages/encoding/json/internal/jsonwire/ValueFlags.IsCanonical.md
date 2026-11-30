# Independent review of `encoding/json/internal/jsonwire.ValueFlags.IsCanonical`

**Verdict: FAITHFUL**

Evidence SHA-256: `7d0b366689844de75f13330db3978312fc5175dddae20a8658c2d2c62b090cb3`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/decode.go:28–30`. Uses bit one exclusively. The literal rows read it before the ensuing write and distinguish it from bit zero.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
