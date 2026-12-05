# Independent review of `encoding/xml.Comment.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `96795b77782fff4823774a5695ff4336543a3bee14494931fc8b62e03d90ea04`

The pinned method delegates to bytes.Clone. The proof and native control preserve nilness and exact bytes and check that writes on either side leave the other unchanged. The shared comparison passed 50,005 profiles per declaration, including five fixed cases and seeds 17, 2718, and 65537. String fields use a lossless byte encoding in the comparison. The model projects byte and attribute slices to nilness and visible contents and represents independent storage by separate write views. Strings are immutable abstract values encoded losslessly by the comparison. Capacity, allocator failures, concurrent access and unsafe address observations are outside the claim.

Pinned Go 1.27.0 on Darwin arm64.

[Model](../../../../lean/GoLean/Encoding/Xml/TokenMethods.lean) · [Comparison](../../../../difftest/encoding/xml/token-methods/check.go) · [Reviewer control](../../../../coverage/packages/encoding/xml/controls/TokenMethods/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=Comment.Copy
```

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
