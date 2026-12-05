# Independent review of `time.Ticker.Reset`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimerMethods.lean) · [Comparison](../../../difftest/time/timer-methods/check.go)

Evidence SHA-256: `952506a911df48d4be69c1f084f85db533c36c13e857906d7255318662fae9b7`

The interval guard runs before checking initialization, as shown by the zero ticker and zero duration fixture. A stopped ticker given a positive interval restarts using that interval for both observations. Keeping the old three-nanosecond recurrence fails the fixed replay.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, synchronous channels, in-range event timestamps and uncontended delivery. There were 50 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected seven altered observations across the four methods.
