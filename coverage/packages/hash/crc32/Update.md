# Independent review of `hash/crc32.Update`

**Verdict: FAITHFUL**

The public proof uses the private dispatch with IEEE initialization enabled. The fresh-process fixture verifies initialization for the shared IEEE pointer, and the warmed control distinguishes equal-content copies. [Model](../../../../lean/GoLean/Hash/CRC32/Dispatch.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent oracle on 51,024 warm profiles and an independent fresh-process control. The registered controls passed. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). The native comparison tests the selected backend against the independent polynomial oracle. The proof models dispatch and delegates arithmetic to the portable recurrence. Machine instructions and synchronization are outside scope. [Comparison](../../../../difftest/hash/crc32/dispatch/check.go) · [Reviewer control](../../../../difftest/hash/crc32/dispatch/review/main.go)

Evidence SHA-256: `d0d815a93e89465e4eefcbcc4466d3153f58642fa685a802f8ff4d39158be8c9`
