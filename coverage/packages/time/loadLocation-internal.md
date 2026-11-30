# Independent review of `time.loadLocation`

**Verdict: FAITHFUL**

Evidence SHA-256: `ee3eac9364cf100f74b75b3ebcf76b6e15261b6bd90d7d68e9377da95ff85159`

The source attempts the ordered directories, embedded callback and shipped zone archive. A successful later parse wins over previous errors. If all fail, the first non-ENOENT error survives. Fixed fixtures distinguish skipping an earlier malformed source, retaining that error when all fail, and placing the embedded callback before the toolchain archive.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,290 shared cases, including 1,290 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Twelve fixed controls rejected twelve altered observations. The scope uses serial fixture source outcomes.
