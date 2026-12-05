# Independent review of `internal/strconv.Atoi`

**Verdict: FAITHFUL**

The pinned fast path handles short signed decimal inputs and falls back to native-width ParseInt for longer strings. The Lean examples check short negative decimal, sign-only and underscore failure, and 32-bit fallback saturation. Reversing the fast-path sign fails the decimal theorem. The native control checks short signed input, bare plus, underscore rejection and saturation at the build’s native width. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/strconv/atoi.go#L215-L247) · [Lean model](../../../../lean/GoLean/Strconv/ParseIntegers.lean)

The Lean theorems establish these named boundary properties. The broader parser correspondence was exercised by the differential comparison. The shared comparison ran 154,666 cases, including 94,666 boundary cases and 20,000 each from seeds 17, 2718, and 65537, against Go 1.27.0 on darwin/arm64. The independent overlay checks 16 targeted profiles at both the public and internal entry points. Native-width cases ran at 64 bits here. [Comparison](../../../../difftest/strconv/parse-integers/check.go) · [Reviewer control](../../../../difftest/strconv/parse-integers/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=internal/strconv SYMBOL=Atoi
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/parse-integers/review
```

Evidence SHA-256: `d5510a42f3f18805eed896190260fedddebe469991c44ed0e3b44ce958490a70`
