# Independent review of `go/constant.rtof`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FloatPromotion.lean) · [Comparison](../../../../difftest/go/constant/float-promotion/check.go)

Evidence SHA-256: `d6d764ac1c4aa25492263f08af1943a69a11574d511adf340433ba6139239eb5`

The pinned helper converts a signed canonical rational using a new big.Float with precision 512 and the default nearest-even rounding mode. The Lean model projects the exact rational value of that rounded result. Its shared rounding helper locates the binary exponent, scales the terms to the significand grid, and increments the quotient only when the remainder is above one half or a tie has an odd quotient. The registered theorem checks the zero result. The full signed finite results are checked by differential comparison. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/go/constant/value.go#L282)

Go 1.27.0 darwin/arm64 and Lean agreed on 986 boundary rows and 60,000 sampled rows across seeds 17, 2718 and 65537. The native overlay also verifies precision 512, nearest-even mode, positive zero, and unchanged input terms. Allocation and exponents outside the recorded feasible domain are outside scope.

The midpoint \(1 + 2^{-512}\) lies halfway between 1 and \(1 + 2^{-511}\). Pinned Go selects 1, and the ties-away mutant selects the higher value. The control also checks the rounding of 1/3 against a rational constructed from exact quotient and remainder.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/float-promotion/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/float-promotion/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
