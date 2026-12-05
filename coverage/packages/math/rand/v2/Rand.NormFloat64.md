# Independent review of `math/rand/v2.Rand.NormFloat64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Ziggurat.lean) · [Comparison](../../../../../difftest/math/rand/v2/ziggurat/check.go)

Evidence SHA-256: `99871eec8fb13cd9008b98de51a16c3a9d2c823ba1e414b6cac71c86fcbf32d2`

Go chooses the normal strip and signed magnitude, then checks its cutoff and tail. The control distinguishes a rejected proposal with a retry and the negative tail after two extra draws. Dropping the negative sign fails the negative-tail fixture.

The independent comparison matched 65,121 scripts for this declaration and covered all 1,152 constant table words. Native replay used Go 1.27.0 darwin/arm64 with seeds 17, 2718 and 65537. Both modeled amd64 profiles passed the literal fixtures. Native amd64 remains unexecuted.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/rand/v2/ziggurat/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
