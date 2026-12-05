# Independent review of `time.Ticker.Stop`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimerMethods.lean) · [Comparison](../../../difftest/time/timer-methods/check.go)

Evidence SHA-256: `a18f94d1a1661e846ec3ddfd2c97d81dd11ae003580dcfcdd9b0e78a38f241f2`

A zero ticker is left without a channel. For an overdue ticker with an open channel, the probe rejects closing the channel or exposing the due value after the stop.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, synchronous channels, in-range event timestamps and uncontended delivery. There were 50 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected seven altered observations across the four methods.
