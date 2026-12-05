# Independent review of `time.Timer.Reset`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimerMethods.lean) · [Comparison](../../../difftest/time/timer-methods/check.go)

Evidence SHA-256: `f5680d7fbd77ca979640507a12c16654115f50a255816225c10c71719748cdbd`

Reset preserves the prior activity indication and replaces the deadline. The due fixture rejects retaining the old timestamp. The received fixture rejects reporting an already read timer as active, and the minimum negative duration is immediately due.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, synchronous channels, in-range event timestamps and uncontended delivery. There were 50 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected seven altered observations across the four methods.
