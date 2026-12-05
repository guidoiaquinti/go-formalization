# Independent review of `time.closefd`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFiles.lean) · [Comparison](../../../difftest/time/zone-files/check.go)

Evidence SHA-256: `9918482c1b5047e9f15ab799524dcbe43cb8a757e64157eaf3ed2b21072d6bc6`

A seek on the just-closed descriptor reports EBADF in the isolated serial harness. Calling close on an invalid descriptor exposes no result. A no-op close would leave a live descriptor and fails the control.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,363 shared cases, including 1,363 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected ten altered observations. The scope uses serial isolated regular files.
