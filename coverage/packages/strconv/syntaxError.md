# Independent review of `strconv.syntaxError`

**Verdict: FAITHFUL**

The value theorem preserves both fields and fixes the public syntax sentinel. The pinned source makes a fresh error object and clones the input. The native control checks distinct objects, independent input storage, and the exact sentinel. Substituting range for syntax fails the field and value theorems. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L272-L274) · [Lean model](../../../lean/GoLean/Strconv/NumberErrors.lean)

The shared comparison ran 60,720 cases on Go 1.27.0 on darwin/arm64. It included 720 boundary cases and 20,000 each from seeds 17, 2718, and 65537. Lean models bytes and the sentinel tag. Go checks object identity and backing storage for a nonempty string. [Comparison](../../../difftest/strconv/number-errors/check.go) · [Reviewer control](../../../difftest/strconv/number-errors/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=strconv SYMBOL=syntaxError
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/number-errors/review
```

Evidence SHA-256: `fb049443215fc9e13a2bc65c4952ab9792d8242b6ed52ddd4535080dc191c291`
