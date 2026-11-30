# Independent review of `time.closefd`

**Verdict: FAITHFUL**

Evidence SHA-256: `0562eb0006e9cd05f411ee5cded68cb8c0d272d5112d26814ebb9ebd9e6a0e1a`

A seek on the just-closed descriptor reports EBADF in the isolated serial harness. Calling close on an invalid descriptor exposes no result. A no-op close would leave a live descriptor and fails the control.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,363 shared cases, including 1,363 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected ten altered observations. The scope uses serial isolated regular files.
