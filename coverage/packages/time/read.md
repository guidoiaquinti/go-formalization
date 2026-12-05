# Independent review of `time.read`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFiles.lean) · [Comparison](../../../difftest/time/zone-files/check.go)

Evidence SHA-256: `26198c22358e38840549e04b5a508cf39fc10f2a90fe3ab1509c5ea1c008c5a1`

A three-byte read starting at cursor one advances to four and checks the actual bytes copied. Go also checks the untouched suffix and exact EBADF on invalid descriptors. The fixed observation rejects retaining the original cursor after a successful read.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,363 shared cases, including 1,363 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected ten altered observations. The scope uses serial isolated regular files.
