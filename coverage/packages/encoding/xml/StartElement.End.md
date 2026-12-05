# Independent review of `encoding/xml.StartElement.End`

**Verdict: FAITHFUL**

Evidence SHA-256: `251ea2cb6ebf035ebfa63829afdda5300007ea1181fe2a988cda1acf7fe84ca8`

The pinned method returns the stored name only. The proof shows both components are unchanged for every attribute list. The native control kept the returned name and verified that later changes to the start value had no effect. The shared comparison passed 50,005 profiles per declaration, including five fixed cases and seeds 17, 2718, and 65537. String fields use a lossless byte encoding in the comparison. The model represents immutable Go strings by abstract values encoded losslessly by the comparison. Parsing is outside the claim.

Pinned Go 1.27.0 on Darwin arm64.

[Model](../../../../lean/GoLean/Encoding/Xml/TokenMethods.lean) · [Comparison](../../../../difftest/encoding/xml/token-methods/check.go) · [Reviewer control](../../../../coverage/packages/encoding/xml/controls/TokenMethods/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=StartElement.End
```

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
