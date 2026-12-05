# Independent review of `time.goFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimerCallbacks.lean) · [Comparison](../../../difftest/time/timer-callbacks/check.go)

Evidence SHA-256: `567f6fa9118fa4b4892795fcef50f647766b809f3b2970928f075f84ea5cc5cc`

The dynamic interface must contain an exact func(). The fixed controls reject accepting nil, a distinct named function type or a different signature. For a valid callback the native harness proves the call returns before releasing the callback, and then observes one completion. The sequence and delta extremes do not change dispatch.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, nonnull callbacks, in-range event timestamps and uncontended delivery. There were 64 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected eight altered observations across the two declarations.
