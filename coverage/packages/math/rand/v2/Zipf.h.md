# Independent review of `math/rand/v2.Zipf.h`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Zipf.lean) · [Comparison](../../../../../difftest/math/rand/v2/zipf/check.go)

Evidence SHA-256: `2afa600a52d155f31564ba3be909dae00eeaae3362aa3d321118b85a0a699c69`

Go applies log to the offset-plus-input, multiplies by the stored exponent difference, applies exp, and multiplies by the stored reciprocal. The control uses v=1, q=2 and argument zero, where the result is -1. Omitting the final multiplication gives +1.

The independent comparison matched 60,600 scripts, with 60,240 valid constructor and helper pairs, 274 retries and 124 source exhaustion cases. Native replay used Go 1.27.0 darwin/arm64 with seeds 17, 2718 and 65537. Both modeled amd64 profiles passed the literal fixtures. Native amd64 remains unexecuted.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/rand/v2/zipf/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
