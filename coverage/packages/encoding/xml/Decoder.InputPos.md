# Independent review of `encoding/xml.Decoder.InputPos`

**Verdict: FAITHFUL**

Evidence SHA-256: `cf075f8d3fd621cdd7cc00273056b94b6a891943d89404ed63e7c1ce3d34acfa`

The pinned calculation subtracts the line start at 64 bits, then narrows to native int and adds one. Lean proves an equivalent modular calculation at 32 and 64 bits. The independent stream control observes byte columns and a deliberately negative synthetic position. Native testing used 64-bit int. The shared comparison passed 50,014 profiles, including 14 fixed cases and seeds 17, 2718, and 65537.

Pinned Go 1.27.0 on Darwin arm64. The proof covers 32-bit and 64-bit int. The fixture samples the active host width and checks public positions at real token boundaries. The model represents nil dereference by a panic outcome and does not model token parsing or panic message text.

[Model](../../../../lean/GoLean/Encoding/Xml/DecoderPosition.lean) · [Comparison](../../../../difftest/encoding/xml/decoder-position/check.go) · [Reviewer control](../../../../difftest/encoding/xml/decoder-position-review/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=Decoder.InputPos
```

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
