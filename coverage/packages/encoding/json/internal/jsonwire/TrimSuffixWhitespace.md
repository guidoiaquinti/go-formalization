# Independent review of `encoding/json/internal/jsonwire.TrimSuffixWhitespace`

**Verdict: FAITHFUL**

Evidence SHA-256: `4036a52df4780c23cfba104564d5341b2b1ca64ecf4b43e654ab585b5d3cec0e`

Reviewed pinned Go 1.27.0 `src/encoding/json/internal/jsonwire/wire.go:21–29`. Removes the maximal suffix over the four JSON whitespace octets. A form feed stays in the retained prefix. Direct checks preserve the original offset and capacity even when the returned slice is empty.

The focused Lean build and 61,296 native and Lean rows matched on darwin/arm64. The independent control compared 20 native and Lean literal rows, rejected 20 alternatives, and checked four direct slice identities. [Independent control](../../../../../../difftest/encoding/json/internal/jsonwire/lexical/review/main.go)
