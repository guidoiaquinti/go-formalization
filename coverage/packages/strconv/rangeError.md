# Independent review of `strconv.rangeError`

**Verdict: FAITHFUL**

The value theorem preserves both fields and fixes the public range sentinel. The pinned source makes a fresh error object and clones the input. The native control checks distinct objects, independent input storage, and the exact sentinel. Substituting syntax for range fails the field and value theorems. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L276-L278) · [Lean model](../../../lean/GoLean/Strconv/NumberErrors.lean)

The shared comparison ran 60,720 cases on Go 1.27.0 on darwin/arm64. It included 720 boundary cases and 20,000 each from seeds 17, 2718, and 65537. Lean models bytes and the sentinel tag. Go checks object identity and backing storage for a nonempty string. [Comparison](../../../difftest/strconv/number-errors/check.go) · [Reviewer control](../../../difftest/strconv/number-errors/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=strconv SYMBOL=rangeError
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/number-errors/review
```

Evidence SHA-256: `2e14e68b82ce0c09aaed06370d6b5adc887c60f338340607619face481cae522`
