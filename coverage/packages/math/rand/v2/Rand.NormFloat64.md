# Independent review of `math/rand/v2.Rand.NormFloat64`

**Verdict: FAITHFUL**

Evidence SHA-256: `e0189339a72bb4dc8d8b272f23f2651b2cd90ed294f06dcde12245bd45aa53b1`

Go chooses the normal strip and signed magnitude, then checks its cutoff and tail. The control distinguishes a rejected proposal with a retry and the negative tail after two extra draws. Dropping the negative sign fails the negative-tail fixture.

The independent comparison matched 65,121 scripts for this declaration and covered all 1,152 constant table words. Native replay used Go 1.27.0 darwin/arm64 with seeds 17, 2718 and 65537. Both modeled amd64 profiles passed the literal fixtures. Native amd64 remains unexecuted.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/rand/v2/ziggurat/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
