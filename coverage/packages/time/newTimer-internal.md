# Independent review of `time.newTimer`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RuntimeTimers.lean) · [Comparison](../../../difftest/time/runtime-timers/check.go)

Evidence SHA-256: `3590e7cb5d5c745ba04b7b000b6df47a4480770e3f1fc99509bed8eac57fbddd`

The direct bridge confirms an initialized channel-free timer. The periodic fixture rejects omitting the second callback and checks exact deadlines, sequence, delay and pointer identity of the callback argument.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,432 rows, including 432 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Three fixed reviewer fixtures rejected seven altered observations. Timer state claims are scoped to serial channel-free callback timers.
