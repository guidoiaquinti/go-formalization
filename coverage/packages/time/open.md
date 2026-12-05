# Independent review of `time.open`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFiles.lean) · [Comparison](../../../difftest/time/zone-files/check.go)

Evidence SHA-256: `bfdbb1c2eac1ad638eaa29075f0dbedb8bc90f32bcc8bfd69663daa2b322d2a0`

The native test checks that a fresh descriptor starts at zero and rejects a write with EBADF. The missing-file fixture returns descriptor zero with exact ENOENT. The control rejects a read-write descriptor outcome.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,363 shared cases, including 1,363 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected ten altered observations. The scope uses serial isolated regular files.
