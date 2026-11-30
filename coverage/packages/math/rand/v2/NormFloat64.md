# Independent review of `math/rand/v2.NormFloat64`

**Verdict: FAITHFUL**

Evidence SHA-256: `6bf5d8210ad962f51507009e2c46cbbdca4d00ed41f155bf82a23ec266740077`

Go delegates to the active global Rand method. The overlay separately calls the actual global function with each scripted source. The control distinguishes selecting the exponential sampler instead, terminating before a retry and dropping the negative normal-tail sign.

The independent comparison matched 65,121 scripts for this declaration and covered all 1,152 constant table words. Native replay used Go 1.27.0 darwin/arm64 with seeds 17, 2718 and 65537. Both modeled amd64 profiles passed the literal fixtures. Native amd64 remains unexecuted.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/rand/v2/ziggurat/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
