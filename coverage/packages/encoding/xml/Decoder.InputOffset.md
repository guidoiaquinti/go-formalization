# Independent review of `encoding/xml.Decoder.InputOffset`

**Verdict: FAITHFUL**

Evidence SHA-256: `85f0da602b4966f08c6789484bdb4bb35764340aed6200d5468e4eafb3d1dc4b`

The pinned method reads the signed 64-bit offset and panics on a nil receiver. The Lean theorem proves that projection for every modeled state. The independent stream check verifies byte offsets across a multibyte rune and newline. The shared comparison passed 50,014 profiles, including 14 fixed cases and seeds 17, 2718, and 65537.

Pinned Go 1.27.0 on Darwin arm64. The model represents nil dereference by a panic outcome and does not model token parsing or panic message text.

[Model](../../../../lean/GoLean/Encoding/Xml/DecoderPosition.lean) · [Comparison](../../../../difftest/encoding/xml/decoder-position/check.go) · [Reviewer control](../../../../difftest/encoding/xml/decoder-position-review/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=Decoder.InputOffset
```

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
