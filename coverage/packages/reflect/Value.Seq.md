# Independent review of `reflect.Value.Seq`

**Verdict: FAITHFUL**

Evidence SHA-256: `0eb306733257946b8368a9ac25e33f43ce692164d5e108930c5fffa1624c1d15`

The pinned iterator yields numeric values in the receiver's type, integer indexes for supported arrays and slices, and byte offsets for strings. Its callback may return false after observing the current value. The model preserves those distinctions and bounds its output at the first false callback. For strings, the generalized `valueSeq_string_decoder` theorem proves that iteration follows cumulative widths from the public UTF-8 decoder for every byte list and callback budget. It covers the use of one-, two-, three-, and four-byte widths, including one-byte recovery for malformed input. [Pinned iterator](https://github.com/golang/go/blob/go1.27.0/src/reflect/iter.go#L38-L117) · [Lean model](../../../lean/GoLean/Reflect/ValueSeq.lean)

The previous theorem left the three- and four-byte advances unconstrained. A variant treating those advances as one byte compiled under the previous proofs and yielded `[0, 2, 3, 4, 5, 6, 7, 8, 9]` for `é日🙂x`, versus `[0, 2, 5, 9]` in Go. I rebuilt that same variant against the repaired model. Lean rejected it in the induction step connecting string iteration to decoder widths. [Comparison](../../../difftest/reflect/value-seq/check.go)

The exact comparison passed 2,019 deterministic profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The restored-runner control passed 14 independently stated Go and Lean witnesses. They cover valid encoding boundaries, malformed sequences, early stopping at a multibyte rune, distinct named integer types, nil indexed containers, and an eager unsupported-kind panic. The verdict applies to the bounded recorded cases. Function-backed iterators, channels, maps, callback panics, and huge integer bounds remain outside scope. [Reviewer control](../../../difftest/reflect/value-seq/review/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.Seq
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/value-seq/review
```
