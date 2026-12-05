# Independent review of `encoding/xml.Decoder.getc`

**Verdict: FAITHFUL**

Evidence SHA-256: `2b11f5fe5f7926833869fee65a4c370dbdcb1e24ce91bb6e0833b83e1e44c4e7`

Lean proves error precedence, pending-byte replay, fresh reader and saved-buffer updates, ordinary EOF, and nil behavior. The native control distinguishes a saved fresh LF from a replayed LF and checks that a stored EOF blocks pending input. Lean rejected bypassing stored errors. The comparison passed 50,010 profiles, including ten fixed cases and seeds 17, 2718, and 65537.

Pinned Go 1.27.0 on Darwin arm64. The model covers a finite byte reader with ordinary EOF, a nil reader interface, the visible saved-buffer bytes, and arbitrary stored error identity. It abstracts other reader errors, typed-nil readers, custom reader side effects, allocation failures, concurrency and panic text. Signed offset is 64-bit and line and pending state use the native int width.

[Model](../../../../lean/GoLean/Encoding/Xml/DecoderByte.lean) · [Comparison](../../../../difftest/encoding/xml/decoder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/xml/decoder-byte-review/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=Decoder.getc
```
