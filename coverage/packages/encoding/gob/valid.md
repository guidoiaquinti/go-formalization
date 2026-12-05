# Independent review of `encoding/gob.valid`

**Verdict: FAITHFUL**

The pinned helper rejects a reflect value of kind Invalid and rejects a nil value only for the Pointer kind. Its theorem characterizes acceptance for every projected kind and nil bit, including acceptance of nil values of other kinds. The model's kind numbers agree with the pinned Go enumeration, and the fixture checks each actual kind. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/encode.go#L278-L286) · [Lean model](../../../../lean/GoLean/Encoding/Gob/Valid.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed 110 deterministic profiles. Nine independent controls cover a missing map key, nil pointer, nonnil pointer to a nil pointer, five nil values of non-Pointer kinds, and a zero integer. Lean rejects applying nil rejection to slices, accepting invalid values, and accepting nil Pointer values. The claim covers the local predicate and excludes encoding, decoding and construction of invalid reflect internals. [Comparison](../../../../difftest/encoding/gob/valid/check.go) · [Reviewer control](../../../../difftest/encoding/gob/valid/review/main.go)

```sh
make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=valid
```

Evidence SHA-256: `c49d5105e38f9aa98a1face8de762c1620a17481b2fe52114f0b954aaddba1e6`
