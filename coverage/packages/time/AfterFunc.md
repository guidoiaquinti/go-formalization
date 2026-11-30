# Independent review of `time.AfterFunc`

**Verdict: FAITHFUL**

Evidence SHA-256: `f863c51192aabd5218c5ce86d208813c772377f0a9ab130c6f9257b6523b9e36`

The pinned wrapper passes a zero period, nil timer channel, and goFunc dispatch. The independent positive fixture checks scheduled fake time, nil channel and no second invocation, while the canceled fixture checks that the callback does not fire. The minimum negative duration is immediately due.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, nonnull callbacks, in-range event timestamps and uncontended delivery. There were 64 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected eight altered observations across the two declarations.
