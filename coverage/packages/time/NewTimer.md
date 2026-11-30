# Independent review of `time.NewTimer`

**Verdict: FAITHFUL**

Evidence SHA-256: `34637b0f4bc621437b8bc5ee680c93d3fdff5f84e616176f7b289d6767a891cf`

The source schedules once with period zero. The synchronous runtime mode exposes capacity zero even though construction passes a buffered channel to the runtime. The delayed one-nanosecond fixture rejects exposing the buffer capacity, retains the scheduled deadline, and probes for any extra value or channel closure.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, synchronous channels, in-range event timestamps and uncontended delivery. There were 33 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected six altered observations across the four constructors.
