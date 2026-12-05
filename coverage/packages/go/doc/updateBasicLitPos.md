# Independent review of `go/doc.updateBasicLitPos`

**Verdict: FAITHFUL**

Evidence SHA-256: `4f67a0ed4d7d350c6111694acaa01f05de5ff94a664f22ebc51dc5f43cee795d`

Pinned Go reads the old effective end before updating the start. It displaces a stored end and leaves an implicit end unset. The Lean proofs capture native-width displacement, the fallback when the new stored end becomes NoPos, and preservation of the literal bytes and kind. The Go comparison also checks the panic for a nil receiver.

The comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64. It included 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The native reviewer control checked a parsed CRLF literal and a synthetic NoPos collision. It rejected a mutant that computed the explicit end from normalized text length.

[Model](../../../../lean/GoLean/Go/Doc/UpdateBasicLitPos.lean) · [Comparison](../../../../difftest/go/doc/update-basic-lit-pos/check.go) · [Control](../../../../difftest/go/doc/update-basic-lit-pos/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=updateBasicLitPos
```
