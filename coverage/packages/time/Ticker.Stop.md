# Independent review of `time.Ticker.Stop`

**Verdict: FAITHFUL**

Evidence SHA-256: `00fc47a3ff06428a092c1a761bdb2c77f3a7fa0305cd3d14b2e90952a12b805e`

A zero ticker is left without a channel. For an overdue ticker with an open channel, the probe rejects closing the channel or exposing the due value after the stop.

The comparison ran Go 1.27.0 darwin/arm64 and Lean using the serial synctest scope, synchronous channels, in-range event timestamps and uncontended delivery. There were 50 boundaries and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent fixed controls rejected seven altered observations across the four methods.
