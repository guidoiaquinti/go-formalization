# Independent review of `strconv.ParseUint`

**Verdict: FAITHFUL**

The wrapper preserves the delegated numeric value and reports nil on success. For failures it passes the operation name, original bytes and parameters to the error wrapper. Changing the operation to ParseInt fails the Lean outcome theorem. The native control checks saturation, syntax on a raw invalid byte, invalid radix and width, and all public diagnostic fields and bytes. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L104-L110) · [Lean model](../../../lean/GoLean/Strconv/ParseIntegers.lean)

The outcome theorem preserves the numeric result and specifies success, syntax, range, invalid base, and invalid bit size. Substituting syntax for range or invalid bit size for invalid base breaks the theorem. The shared comparison ran 154,666 cases, including 94,666 boundary cases and 20,000 each from seeds 17, 2718, and 65537, against Go 1.27.0 on darwin/arm64. The independent overlay checks 16 targeted profiles at both the public and internal entry points. Native-width cases ran at 64 bits here. [Comparison](../../../difftest/strconv/parse-integers/check.go) · [Reviewer control](../../../difftest/strconv/parse-integers/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=strconv SYMBOL=ParseUint
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/parse-integers/review
```

Evidence SHA-256: `7c81c4181e84c448d51c89ac35318d76f5a2c4975157a90a942091b355d3f62e`
