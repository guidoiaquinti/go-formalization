# Independent review of `encoding/xml.CharData.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `ee70c7db55f15d56afeacb427f047e5980807a5ce6c3cecedbe1ed2093e6359f`

The pinned declaration delegates to bytes.Clone. The proof preserves nilness and all visible bytes and gives each view independent writes. The comparison passed 50,007 profiles, including seven boundary cases and seeds 17, 2718, and 65537. The native control distinguishes nil from nonnil empty and observes writes in both directions on a nonempty subslice. The kernel rejected a mutation that discarded the copied bytes. Concrete backing addresses and capacities are outside the claim.

Pinned Go 1.27.0 on Darwin arm64.

[Model](../../../../lean/GoLean/Encoding/Xml/CharDataCopy.lean) · [Comparison](../../../../difftest/encoding/xml/chardata-copy/check.go) · [Reviewer control](../../../../coverage/packages/encoding/xml/controls/CharDataCopy/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=CharData.Copy
```

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
