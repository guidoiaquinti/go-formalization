# Independent review of `strconv.NumError.Error`

**Verdict: FAITHFUL**

The pinned method concatenates the operation, quoted input and callback text. The Lean byte theorem fixes the layout for arbitrary callback bytes, and the panic theorem covers a nil receiver, nil underlying error and callback panic. Replacing the leading package name fails the byte theorem. The independent native control checks embedded NUL, escaped invalid bytes, exactly one call per invocation, and the original recovered panic token. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L251-L260) · [Lean model](../../../lean/GoLean/Strconv/NumberErrors.lean)

The shared comparison ran 60,720 cases on Go 1.27.0 on darwin/arm64. It included 720 boundary cases and 20,000 each from seeds 17, 2718, and 65537. Lean models the callback result and panic as separate outcomes. Go checks the exact callback count and panic value. [Comparison](../../../difftest/strconv/number-errors/check.go) · [Reviewer control](../../../difftest/strconv/number-errors/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=strconv SYMBOL=NumError.Error
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/number-errors/review
```

Evidence SHA-256: `32ead8040c2745d93cbfbd8d0b55162dc9ecc3199e02352c44552ef46228cd83`
