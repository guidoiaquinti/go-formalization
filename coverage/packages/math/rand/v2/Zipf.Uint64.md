# Independent review of `math/rand/v2.Zipf.Uint64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Zipf.lean) · [Comparison](../../../../../difftest/math/rand/v2/zipf/check.go)

Evidence SHA-256: `db2bf88936feddb234cec5686d6f2c668735db9280892ce0a733b19c9167d3d0`

The source draws low-bit Float64 proposals and uses the shortcut and rejection-inversion tests. The control checks a successful first draw, source exhaustion and a two-draw retry. Changing the source words to feed their high 53 bits as the proposal yields a different outcome.

The independent comparison matched 60,600 scripts, with 60,240 valid constructor and helper pairs, 274 retries and 124 source exhaustion cases. Native replay used Go 1.27.0 darwin/arm64 with seeds 17, 2718 and 65537. Both modeled amd64 profiles passed the literal fixtures. Native amd64 remains unexecuted.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/rand/v2/zipf/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
