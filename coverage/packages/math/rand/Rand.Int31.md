# Independent review of `math/rand.Rand.Int31`

**Verdict: HOLLOW**

The pinned method takes bits 62 through 32 of a single Int63 reply. The theorem relates the shift to unsigned division. The fixed control distinguishes it from the Uint32 shift, and replacing the shift by 31 failed the proof.

The shared comparison covers 102,013 profiles per method, including 13 boundary cases and both source interfaces for samples seeded with PCG (17,0), (103,0), and (2027,0). Ran the comparison on Go 1.27.0 darwin/arm64. The independent controls passed via `go run ./coverage/packages/math/rand/controls/Words`. Generator state evolution and statistical properties are outside claim scope.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The registered exact-output equation requires a successful Int63 reply. It does not characterize the claimed absent receiver/source and source panic boundaries, including whether the source was called before the panic.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `6c7571885acc67b53e820bafe38fd52dfd196258202d10999972effeac66c9eb`
