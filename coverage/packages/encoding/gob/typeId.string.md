# Independent review of `encoding/gob.typeId.string`

**Verdict: FAITHFUL**

The pinned source returns `<nil>` for zero, a negative ID, or an absent descriptor. A populated slot uses the descriptor's display verbatim. The Lean equations distinguish all three lookup classes, including empty display text. A stored descriptor's formatter is an input to the model.

The exact Go 1.27.0 darwin/arm64 comparison passed 384 deterministic profiles. The independent native control checks a populated empty display, a map hole, a named array whose display differs from its name, zero, and a negative ID. The Lean control also assigns display text to the symbolic slot zero to confirm that the explicit zero rule wins. Returning `<nil>` for an empty populated display fails the present-slot theorem and changes the first control result.

```sh
make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=typeId.string
```

[Model](../../../../lean/GoLean/Encoding/Gob/TypeIDString.lean) · [Comparison](../../../../difftest/encoding/gob/type-id-string/check.go) · [Independent control](../../../../difftest/encoding/gob/type-id-string/review/main.go)

Evidence SHA-256: `7593f88cd7d628e39c25c84e303d32cef33b5bff819432b92770b3bb3a507e5f`
