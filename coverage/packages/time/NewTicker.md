# Independent review of `time.NewTicker`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimerConstructors.lean) · [Comparison](../../../difftest/time/timer-constructors/check.go)

Evidence SHA-256: `171e7cdb3ce7865594cca15e3fddb0630cbe543149e321d9fe7a897dc8315a63`

The nonpositive guard precedes allocation and produces the pinned panic. Positive cases use the interval for both first deadline and recurrence. The four-nanosecond fixture rejects a one-nanosecond recurrence.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, synchronous channels, in-range event timestamps and uncontended delivery. There were 33 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected six altered observations across the four constructors.
