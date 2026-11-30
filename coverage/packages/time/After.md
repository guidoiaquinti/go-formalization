# Independent review of `time.After`

**Verdict: FAITHFUL**

Evidence SHA-256: `a24f7fc968e2c7a8ba8456d3c407f1ebeb9691ad50b85de523a0d65224ac9345`

The wrapper returns NewTimer’s one-shot channel. The delayed one-nanosecond fixture rejects using receipt time as the event timestamp. The negative-duration and later probe checks distinguish a due timer from a repeated or closed channel.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, synchronous channels, in-range event timestamps and uncontended delivery. There were 33 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected six altered observations across the four constructors.
