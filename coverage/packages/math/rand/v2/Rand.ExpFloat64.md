# Independent review of `math/rand/v2.Rand.ExpFloat64`

**Verdict: FAITHFUL**

Evidence SHA-256: `ab865f60cdc29cbe39e63d97631c82ab41f8d55bbbf42796cc235d4136c35b0e`

Go chooses a strip and unsigned magnitude from one source word. The control covers a direct scale calculation, nonfast acceptance, rejection and retry, and the strip-zero logarithmic tail. Returning a scaled strip-zero word without the logarithmic draw is rejected.

The independent comparison matched 65,121 scripts for this declaration and covered all 1,152 constant table words. Native replay used Go 1.27.0 darwin/arm64 with seeds 17, 2718 and 65537. Both modeled amd64 profiles passed the literal fixtures. Native amd64 remains unexecuted.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/rand/v2/ziggurat/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
