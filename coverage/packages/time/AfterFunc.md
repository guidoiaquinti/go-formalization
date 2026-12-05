# Independent review of `time.AfterFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimerCallbacks.lean) · [Comparison](../../../difftest/time/timer-callbacks/check.go)

Evidence SHA-256: `9bf79f25fa2f7b8be71aa993a87ca30ca0038c470e2b94ab4352ef180bb8fa8a`

The pinned wrapper passes a zero period, nil timer channel, and goFunc dispatch. The independent positive fixture checks scheduled fake time, nil channel and no second invocation, while the canceled fixture checks that the callback does not fire. The minimum negative duration is immediately due.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, nonnull callbacks, in-range event timestamps and uncontended delivery. There were 64 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected eight altered observations across the two declarations.
