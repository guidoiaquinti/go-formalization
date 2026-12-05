# Independent review of `math/rand.Rand.Int63`

**Verdict: HOLLOW**

The pinned method calls the receiver source once and returns its word unchanged. The model holds one observed reply and an invocation trace. The fixed control requires preservation of the full 63-bit value and one source call. Returning zero instead failed the word theorem.

The shared comparison covers 102,013 profiles per method, including 13 boundary cases and both source interfaces for samples seeded with PCG (17,0), (103,0), and (2027,0). Ran the comparison on Go 1.27.0 darwin/arm64. The independent controls passed via `go run ./coverage/packages/math/rand/controls/Words`. Generator state evolution and statistical properties are outside claim scope.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The registered exact-output equation requires a successful Int63 reply. It does not characterize the claimed absent receiver/source and source panic boundaries, including whether the source was called before the panic.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `d9a15eae54338f96a810037c4f88d71dfdb3189111ae6df5922b0390c15c80ea`
