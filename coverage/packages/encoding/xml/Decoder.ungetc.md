# Independent review of `encoding/xml.Decoder.ungetc`

**Verdict: FAITHFUL**

Evidence SHA-256: `25de486a117ab7676fe0f1643e3f3330409f5d2573c8f63a989697f896eac01a`

Lean proves replacement of the pending byte, offset decrement and conditional line decrement. The independent control confirms that rewinding a newline leaves the line-start offset unchanged and that replay does not duplicate the saved byte. The comparison passed 50,010 profiles, including ten fixed cases and seeds 17, 2718, and 65537.

Pinned Go 1.27.0 on Darwin arm64. The model represents reader position, visible saved-buffer bytes and stored error identity, excludes memory representation, concurrency and panic text, and models signed offset as 64-bit and line and pending state at native int width.

[Model](../../../../lean/GoLean/Encoding/Xml/DecoderByte.lean) · [Comparison](../../../../difftest/encoding/xml/decoder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/xml/decoder-byte-review/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=Decoder.ungetc
```
