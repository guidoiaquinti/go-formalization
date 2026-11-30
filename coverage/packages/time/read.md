# Independent review of `time.read`

**Verdict: FAITHFUL**

Evidence SHA-256: `616accad4ee170ab2e7e923a5c2c202d981cc970e8cc4bcacc425656cc93fb0a`

A three-byte read starting at cursor one advances to four and checks the actual bytes copied. Go also checks the untouched suffix and exact EBADF on invalid descriptors. The fixed observation rejects retaining the original cursor after a successful read.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,363 shared cases, including 1,363 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected ten altered observations. The scope uses serial isolated regular files.
