# Independent review of `strconv.ParseInt`

**Verdict: FAITHFUL**

The wrapper preserves the delegated numeric value and wraps status with ParseInt and the original signed input. Changing the operation to ParseUint fails the Lean outcome theorem. The native control checks the signed cutoff, exact range sentinel, and a raw invalid byte following the sign. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L137-L143) · [Lean model](../../../lean/GoLean/Strconv/ParseIntegers.lean)

The outcome theorem preserves the numeric result and specifies success, syntax, range, invalid base, and invalid bit size. Substituting syntax for range or invalid bit size for invalid base breaks the theorem. The shared comparison ran 154,666 cases, including 94,666 boundary cases and 20,000 each from seeds 17, 2718, and 65537, against Go 1.27.0 on darwin/arm64. The independent overlay checks 16 targeted profiles at both the public and internal entry points. Native-width cases ran at 64 bits here. [Comparison](../../../difftest/strconv/parse-integers/check.go) · [Reviewer control](../../../difftest/strconv/parse-integers/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=strconv SYMBOL=ParseInt
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/parse-integers/review
```

Evidence SHA-256: `e11f9c9f5f422fcb126f53828b86f708b71e813553fba67589cbed28471856bf`
