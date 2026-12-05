# Independent review of `time.preadn`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFiles.lean) · [Comparison](../../../difftest/time/zone-files/check.go)

Evidence SHA-256: `618b4326dfa10d783600ae8a0a2109cd0c17e7b72ee0671e98cc912dcb93002b`

The negative offset is relative to end, allowing a populated prefix before a short-read error. Controls distinguish seeking from the wrong origin, silently accepting a partial read, and skipping the seek on an empty buffer. The native replay checks copied data, untouched suffix and exact error branches.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,363 shared cases, including 1,363 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected ten altered observations. The scope uses serial isolated regular files.
