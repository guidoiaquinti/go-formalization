# Independent review of `time.Timer.Reset`

**Verdict: FAITHFUL**

Evidence SHA-256: `751666896e27dc21bc357a466c99fbeb2f55e743cfebf9618a4e4fea652d08db`

Reset preserves the prior activity indication and replaces the deadline. The due fixture rejects retaining the old timestamp. The received fixture rejects reporting an already read timer as active, and the minimum negative duration is immediately due.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, synchronous channels, in-range event timestamps and uncontended delivery. There were 50 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected seven altered observations across the four methods.
