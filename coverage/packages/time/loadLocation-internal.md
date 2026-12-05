# Independent review of `time.loadLocation`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneLoader.lean) · [Comparison](../../../difftest/time/zone-loader/check.go)

Evidence SHA-256: `2cbe36c32f692690a9ed45d7453534621a759ce550a470a6e66287533fc14662`

The source attempts the ordered directories, embedded callback and shipped zone archive. A successful later parse wins over previous errors. If all fail, the first non-ENOENT error survives. Fixed fixtures distinguish skipping an earlier malformed source, retaining that error when all fail, and placing the embedded callback before the toolchain archive.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,290 shared cases, including 1,290 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Twelve fixed controls rejected twelve altered observations. The scope uses serial fixture source outcomes.
