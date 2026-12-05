# Independent review of `strconv.Atoi`

**Verdict: FAITHFUL**

The wrapper preserves the native-width Atoi result and attaches the original input with the Atoi operation name. Changing the operation to ParseInt fails the Lean outcome theorem. The native control distinguishes native-width range saturation from malformed syntax and checks the operation, original input, and error identity. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L146-L152) · [Lean model](../../../lean/GoLean/Strconv/ParseIntegers.lean)

The outcome theorem preserves the numeric result and specifies success, syntax, range, invalid base, and invalid bit size. Substituting syntax for range or invalid bit size for invalid base breaks the theorem. The shared comparison ran 154,666 cases, including 94,666 boundary cases and 20,000 each from seeds 17, 2718, and 65537, against Go 1.27.0 on darwin/arm64. The independent overlay checks 16 targeted profiles at both the public and internal entry points. Native-width cases ran at 64 bits here. [Comparison](../../../difftest/strconv/parse-integers/check.go) · [Reviewer control](../../../difftest/strconv/parse-integers/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=strconv SYMBOL=Atoi
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/parse-integers/review
```

Evidence SHA-256: `5a1dd77efbaa3e8aa6778285528451f6cf0cb94e02004d5c627a70a6e7bb614f`
