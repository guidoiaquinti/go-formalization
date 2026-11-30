# Independent review of `encoding/json/internal/jsonwire.ConsumeTrue`

**Verdict: FAITHFUL**

Evidence SHA-256: `6d37186f9237f363a560b7f34bfbf91e7c966ba684ed8073b35919b332dd9500`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/decode.go:65–73`. Consumes only lowercase true, regardless of the trailing bytes. A capitalized first byte gives zero.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
