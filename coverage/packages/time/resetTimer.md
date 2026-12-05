# Independent review of `time.resetTimer`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RuntimeTimers.lean) · [Comparison](../../../difftest/time/runtime-timers/check.go)

Evidence SHA-256: `755a7cfb26c9aa295fdb19483d25e057bc730990ca9f75a90e496c7a05c07aac`

The fixed serial timer fixtures reject keeping an earlier schedule, computing replacement relative to the original start after expiration, and returning true after a prior stop. The native fixture reuses the original callback argument and observes timer offsets inside a synctest bubble.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,432 rows, including 432 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Three fixed reviewer fixtures rejected seven altered observations. Timer state claims are scoped to serial channel-free callback timers.
