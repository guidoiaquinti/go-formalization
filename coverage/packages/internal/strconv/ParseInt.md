# Independent review of `internal/strconv.ParseInt`

**Verdict: FAITHFUL**

The model removes the sign, delegates the magnitude parse, and uses asymmetric signed cutoffs. The boundary theorems check positive and negative one-bit limits and the signed eight-bit minimum and maximum. Saturating the exact negative cutoff fails the theorems. The direct native control observes the pinned one-bit behavior for `1`, `-1`, and `-2`, including the retained `-1` with nil error when the unsigned parse saturates to the negative cutoff. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/strconv/atoi.go#L172-L212) · [Lean model](../../../../lean/GoLean/Strconv/ParseIntegers.lean)

The Lean theorems establish these named boundary properties. The broader parser correspondence was exercised by the differential comparison. The shared comparison ran 154,666 cases, including 94,666 boundary cases and 20,000 each from seeds 17, 2718, and 65537, against Go 1.27.0 on darwin/arm64. The independent overlay checks 16 targeted profiles at both the public and internal entry points. Native-width cases ran at 64 bits here. [Comparison](../../../../difftest/strconv/parse-integers/check.go) · [Reviewer control](../../../../difftest/strconv/parse-integers/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=internal/strconv SYMBOL=ParseInt
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/parse-integers/review
```

Evidence SHA-256: `554ee5ab3c038aff7e3176148cda763300178696c2035b7f3d2687145de6fe5c`
