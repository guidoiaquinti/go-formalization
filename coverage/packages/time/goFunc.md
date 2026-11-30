# Independent review of `time.goFunc`

**Verdict: FAITHFUL**

Evidence SHA-256: `d0e5b840b9842a4831275c4093a124f2f74f5f881b4c1fac66e2d44d93c25bd2`

The dynamic interface must contain an exact func(). The fixed controls reject accepting nil, a distinct named function type or a different signature. For a valid callback the native harness proves the call returns before releasing the callback, and then observes one completion. The sequence and delta extremes do not change dispatch.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, nonnull callbacks, in-range event timestamps and uncontended delivery. There were 64 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected eight altered observations across the two declarations.
