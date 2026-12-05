# Independent review of `time.After`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimerConstructors.lean) · [Comparison](../../../difftest/time/timer-constructors/check.go)

Evidence SHA-256: `47ad76529c2eabc26164fc26168c4df84c156916a26784001561eaf5e7caf5a6`

The wrapper returns NewTimer’s one-shot channel. The delayed one-nanosecond fixture rejects using receipt time as the event timestamp. The negative-duration and later probe checks distinguish a due timer from a repeated or closed channel.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, synchronous channels, in-range event timestamps and uncontended delivery. There were 33 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected six altered observations across the four constructors.
