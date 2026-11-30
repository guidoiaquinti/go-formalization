# Independent review of `time.open`

**Verdict: FAITHFUL**

Evidence SHA-256: `c08b55681688f82d2d399f780fbc9340b5f36ddafed87743a5a486471c65cfc2`

The native test checks that a fresh descriptor starts at zero and rejects a write with EBADF. The missing-file fixture returns descriptor zero with exact ENOENT. The control rejects a read-write descriptor outcome.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,363 shared cases, including 1,363 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected ten altered observations. The scope uses serial isolated regular files.
