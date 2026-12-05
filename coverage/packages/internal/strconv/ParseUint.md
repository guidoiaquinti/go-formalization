# Independent review of `internal/strconv.ParseUint`

**Verdict: FAITHFUL**

The pinned parser checks empty input before arguments and checks the base before the width. It infers the base only for base zero, validates each digit before checking that step for overflow, and checks underscore adjacency only after accumulation succeeds. The reviewed Lean boundary theorem covers inferred hex, overflow before a later bad byte, rejected trailing underscore, and invalid-base precedence. Returning zero instead of the saturated value on overflow fails that theorem. The native control distinguishes `256\xff` (range, 255) from `25\xff6` (syntax, 0) in base 10 at width 8. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/strconv/atoi.go#L47-L145) · [Lean model](../../../../lean/GoLean/Strconv/ParseIntegers.lean)

The Lean theorems establish these named boundary properties. The broader parser correspondence was exercised by the differential comparison. The shared comparison ran 154,666 cases, including 94,666 boundary cases and 20,000 each from seeds 17, 2718, and 65537, against Go 1.27.0 on darwin/arm64. The independent overlay checks 16 targeted profiles at both the public and internal entry points. Native-width cases ran at 64 bits here. [Comparison](../../../../difftest/strconv/parse-integers/check.go) · [Reviewer control](../../../../difftest/strconv/parse-integers/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=internal/strconv SYMBOL=ParseUint
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/parse-integers/review
```

Evidence SHA-256: `b2fd4dc7115acb5fcd43c059a238dcc304572cb668511feb92200846f9a271f8`
