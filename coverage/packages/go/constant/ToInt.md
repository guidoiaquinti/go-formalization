# Independent review of `go/constant.ToInt`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ToInt.lean) · [Comparison](../../../../difftest/go/constant/to-int/check.go)

Evidence SHA-256: `37eafb2e531174034b2364cde6d1a088ead2d4c996c68dc1baa0ac8369f96e57`

The Go 1.27.0 source preserves the existing integer carrier, converts an integral rational using its numerator, and otherwise handles eligible float values by exact conversion followed by two 508-bit directed rounding passes. The Lean model derives the binary exponent from exact fraction terms, then tests the integer value at each of the same grid points in source order. The guarded exponent bounds and the failure of a noninteger grid point are observable in the differential. The model delegates complex reduction to its ToFloat model. It propagates a panic from the imaginary Sign check.

The Lean theorems cover carrier preservation, nonintegral rational and infinity rejection, unknown imaginary parts, both rounding directions, a nonintegral grid point and precedence when both passes would succeed. The Go differential uses bit lengths and trailing zero counts as an independent dyadic oracle. On darwin/arm64 it matched Lean and the pinned Go carrier observations on 558 boundaries and 60,000 samples with seeds 17, 2718 and 65537.

The reviewer control uses ten independent literal outcomes and rejects ten altered outcomes. It observes retaining the rational numerator, each directed rounding pass, toward-zero precedence, the exclusive exponent boundary and the wrong-type panic. Run it with `go run difftest/go/constant/to-int/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
