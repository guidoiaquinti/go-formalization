# Independent review of `go/constant.ToFloat`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ToFloat.lean) · [Comparison](../../../../difftest/go/constant/to-float/check.go)

Evidence SHA-256: `b3cadcf6ea11ce28d31b58dfa9fc17db98557e83bbc9083f8e8dd1e3d52eb1e5`

The Go type switch converts compact integers to exact rationals and uses the magnitude bit count to select exact rational conversion below 4096 bits or 512-bit floating conversion at and above 4096 bits. The latter is a fresh big.Float with nearest-even rounding. Rational and floating inputs preserve their carriers. Complex input calls Sign on the imaginary component before recurring on the real operand, so an imaginary zero permits conversion and an unsupported imaginary operand can panic. The Lean model follows this sequence and delegates integer rounding to the exact nearest-even helper. The theorems characterize the small and wide branches, carrier preservation, and representative complex outcomes. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/go/constant/value.go#L930-L945)

The Go overlay compares full rational terms, finite float terms and precision, negative zero, infinities, retained backing identities, Unknown and panic text. Its rounding oracle independently uses the remainder and quotient parity on the grid of 512-significant-bit integers. Go 1.27.0 darwin/arm64 and Lean agreed on 510 boundary cases and 60,000 samples across seeds 17, 2718 and 65537. The scope is initialized finite acyclic carriers, with allocation layout and impractically large exponents outside the claim.

The independent control confirms that the 4095-bit integer (2^{4095}-1) remains an exact rational. At the 4096-bit midpoint (2^{4095}+2^{3583}), pinned Go returns the lower even value (2^{4095}) at precision 512. A ties-away mutant selects (2^{4095}+2^{3584}) and is rejected.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/to-float/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/to-float/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
