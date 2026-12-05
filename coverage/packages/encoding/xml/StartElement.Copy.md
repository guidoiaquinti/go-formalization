# Independent review of `encoding/xml.StartElement.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `dc13cde02d242f0344b4f50d88ad16aa617b3399db34512e470c237e912ebf8b`

The pinned method copies each attribute into a newly made slice. The proof fixes the element name and attribute order and distinguishes the nonnil empty result from a nil input. Lean rejected returning the original attribute view, and the native control tested mutation in both directions. The shared comparison passed 50,005 profiles per declaration, including five fixed cases and seeds 17, 2718, and 65537. String fields use a lossless byte encoding in the comparison. The model projects byte and attribute slices to nilness and visible contents and represents independent storage by separate write views. Strings are immutable abstract values encoded losslessly by the comparison. Capacity, allocator failures, concurrent access and unsafe address observations are outside the claim.

Pinned Go 1.27.0 on Darwin arm64.

[Model](../../../../lean/GoLean/Encoding/Xml/TokenMethods.lean) · [Comparison](../../../../difftest/encoding/xml/token-methods/check.go) · [Reviewer control](../../../../coverage/packages/encoding/xml/controls/TokenMethods/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=StartElement.Copy
```

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
