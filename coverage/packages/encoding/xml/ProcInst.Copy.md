# Independent review of `encoding/xml.ProcInst.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `81b621131c01149de16349e9577ab3aad7e158cce447340f6dc90ccd75b89fb8`

The pinned method clones Inst and copies Target by value. The proofs and the native fixture preserve the exact target and instruction bytes and show that writes to one instruction slice leave the other unchanged. The shared comparison passed 50,005 profiles per declaration, including five fixed cases and seeds 17, 2718, and 65537. String fields use a lossless byte encoding in the comparison. The model projects byte and attribute slices to nilness and visible contents and represents independent storage by separate write views. Strings are immutable abstract values encoded losslessly by the comparison. Capacity, allocator failures, concurrent access and unsafe address observations are outside the claim.

Pinned Go 1.27.0 on Darwin arm64.

[Model](../../../../lean/GoLean/Encoding/Xml/TokenMethods.lean) · [Comparison](../../../../difftest/encoding/xml/token-methods/check.go) · [Reviewer control](../../../../coverage/packages/encoding/xml/controls/TokenMethods/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=ProcInst.Copy
```

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
