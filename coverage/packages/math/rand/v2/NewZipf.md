# Independent review of `math/rand/v2.NewZipf`

**Verdict: FAITHFUL**

Evidence SHA-256: `3bba8115aa0fe2ad444056018694f4dbb47ba78a3c9f20c893a7eb0fc2c74f41`

Go rejects s at or below one and v below one, then initializes the fields without drawing from the supplied source. The control independently exercises both rejection gates and compares the eight stored fields and source identity on a valid initialized state.

The independent comparison matched 60,600 scripts, with 60,240 valid constructor and helper pairs, 274 retries and 124 source exhaustion cases. Native replay used Go 1.27.0 darwin/arm64 with seeds 17, 2718 and 65537. Both modeled amd64 profiles passed the literal fixtures. Native amd64 remains unexecuted.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/rand/v2/zipf/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
