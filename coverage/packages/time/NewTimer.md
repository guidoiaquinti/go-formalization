# Independent review of `time.NewTimer`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimerConstructors.lean) · [Comparison](../../../difftest/time/timer-constructors/check.go)

Evidence SHA-256: `cf96b93fb88103b8f2e2ec4e6bd296fbf2661fdce8075ab05e8bb6082321987b`

The source schedules once with period zero. The synchronous runtime mode exposes capacity zero even though construction passes a buffered channel to the runtime. The delayed one-nanosecond fixture rejects exposing the buffer capacity, retains the scheduled deadline, and probes for any extra value or channel closure.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, synchronous channels, in-range event timestamps and uncontended delivery. There were 33 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected six altered observations across the four constructors.
