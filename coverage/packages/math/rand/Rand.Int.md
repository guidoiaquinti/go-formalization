# Independent review of `math/rand.Rand.Int`

**Verdict: HOLLOW**

The pinned method converts the Int63 result through uint and clears the native sign bit. The model preserves that operation and the theorems identify distinct 32-bit and 64-bit results. The native control distinguishes the widths using a fixed low-bit payload and requires one pull. Removing sign clearing breaks the 32-bit correspondence proof. The native run exercises 64 bits.

The shared comparison covers 102,013 profiles per method, including 13 boundary cases and both source interfaces for samples seeded with PCG (17,0), (103,0), and (2027,0). Ran the comparison on Go 1.27.0 darwin/arm64. The independent controls passed via `go run ./coverage/packages/math/rand/controls/Words`. Generator state evolution and statistical properties are outside claim scope.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The registered exact-output equation requires a successful Int63 reply. It does not characterize the claimed absent receiver/source and source panic boundaries, including whether the source was called before the panic.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `9bd32914ddab00ca71a2253c363bc7c5501bddf3280080cd49cdf30e16b195ef`
