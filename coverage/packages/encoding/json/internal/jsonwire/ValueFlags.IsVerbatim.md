# Independent review of `encoding/json/internal/jsonwire.ValueFlags.IsVerbatim`

**Verdict: FAITHFUL**

Evidence SHA-256: `d22773e78eed379bea92201c2ea7af3030f7ffbf74d3e691ee683ba44a5ce380`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/decode.go:28–30`. Uses bit zero exclusively. The literal rows read it before the ensuing write and distinguish it from bit one.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
