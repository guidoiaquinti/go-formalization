# Independent review of `encoding/gob.gobEncoderType.safeString`

**Verdict: FAITHFUL**

The pinned method returns the stored name byte-for-byte and leaves the caller's seen map alone. The Lean theorem establishes both facts for any nonnil descriptor, including a nil seen map. The native fixture checks descriptor identity and map contents as well as output.

The exact Go 1.27.0 darwin/arm64 comparison passed 5,360 deterministic profiles. The independent Go and Lean control checks a name containing a NUL and an invalid UTF-8 byte on a staged descriptor. The four map cases cover nil, a true receiver, a false receiver, and an absent receiver entry. Dropping the map or filtering out NULs fails the theorem and disagrees with the control.

```sh
make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=gobEncoderType.safeString
```

[Model](../../../../lean/GoLean/Encoding/Gob/GobEncoderTypeSafeString.lean) · [Comparison](../../../../difftest/encoding/gob/gob-encoder-type-safe-string/check.go) · [Independent control](../../../../difftest/encoding/gob/gob-encoder-type-safe-string/review/main.go)

Evidence SHA-256: `b202400c9749af24dda6154be1fc39cd9f12ababa3f54a0251e61c47f78f4f7c`
