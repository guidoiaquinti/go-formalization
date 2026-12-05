# Independent review of `math/rand/v2.Rand.ExpFloat64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Ziggurat.lean) · [Comparison](../../../../../difftest/math/rand/v2/ziggurat/check.go)

Evidence SHA-256: `1da9cd9c1e0263b817eb710f9bea2e84cae809f6393b8c7c1f8d0f2dab4c186c`

Go chooses a strip and unsigned magnitude from one source word. The control covers a direct scale calculation, nonfast acceptance, rejection and retry, and the strip-zero logarithmic tail. Returning a scaled strip-zero word without the logarithmic draw is rejected.

The independent comparison matched 65,121 scripts for this declaration and covered all 1,152 constant table words. Native replay used Go 1.27.0 darwin/arm64 with seeds 17, 2718 and 65537. Both modeled amd64 profiles passed the literal fixtures. Native amd64 remains unexecuted.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/rand/v2/ziggurat/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
