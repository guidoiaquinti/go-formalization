# Independent review of `encoding/gob.float64FromBits`

**Verdict: FAITHFUL**

The pinned helper reverses the input bytes and passes the resulting bit pattern to `math.Float64frombits`. The pointwise Lean theorem fixes the input location of every output bit for every 64-bit word. The round-trip theorem composes that permutation with `floatBits` and proves that all bits return to their original position. The result is projected to the exact binary64 representation. Wire parsing and float arithmetic are outside scope. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/decode.go#L312-L315) · [Lean model](../../../../lean/GoLean/Encoding/Gob/Float64FromBits.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 51,144 words in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=float64FromBits`. The corpus includes 16 boundary patterns, all single-bit patterns and complements, and 17,000 arbitrary uint64 words per PCG seed pair `(17,0)`, `(103,0)` and `(2027,0)`. The independent native control passed ten observations on five literal byte patterns and their round trips with `floatBits`. Those cases include negative zero, a negative subnormal, an asymmetric ordinary pattern, and NaNs with distinct payloads and signs. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/float64-from-bits/review`. [Reviewer control](../../../../difftest/encoding/gob/float64-from-bits/review/main.go)

Replacing the byte permutation with identity, masking away the resulting sign bit, and canonicalizing NaN payloads each failed `float64FromBits_bytePositions`. The native literal cases distinguish all three changes.

Evidence SHA-256: `79bf9dccb8f9277f98ae7a789a6f788c25daedae08e0ce42f08bef197dfd8deb`
