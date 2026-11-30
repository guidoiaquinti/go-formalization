# Independent review of `go/constant.ToInt`

**Verdict: FAITHFUL**

Evidence SHA-256: `80a22791c0678b74e3b29c6f14141843761b6d1dc990065d64349faeba49cc33`

The Go 1.27.0 source preserves the existing integer carrier, converts an integral rational using its numerator, and otherwise handles eligible float values by exact conversion followed by two 508-bit directed rounding passes. The Lean model derives the binary exponent from exact fraction terms, then tests the integer value at each of the same grid points in source order. The guarded exponent bounds and the failure of a noninteger grid point are observable in the differential. The model delegates complex reduction to its ToFloat model. It propagates a panic from the imaginary Sign check.

The Lean theorems cover carrier preservation, nonintegral rational and infinity rejection, unknown imaginary parts, both rounding directions, a nonintegral grid point and precedence when both passes would succeed. The Go differential uses bit lengths and trailing zero counts as an independent dyadic oracle. On darwin/arm64 it matched Lean and the pinned Go carrier observations on 558 boundaries and 60,000 samples with seeds 17, 2718 and 65537.

The reviewer control uses ten independent literal outcomes and rejects ten altered outcomes. It observes retaining the rational numerator, each directed rounding pass, toward-zero precedence, the exclusive exponent boundary and the wrong-type panic. Run it with `go run difftest/go/constant/to-int/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
