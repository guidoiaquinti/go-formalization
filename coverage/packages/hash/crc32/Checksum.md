# Independent review of `hash/crc32.Checksum`

**Verdict: FAITHFUL**

The proof uses the private dispatch with an initial CRC of zero and IEEE initialization enabled. The native controls check both the zero start and the cold initialization behavior. [Model](../../../../lean/GoLean/Hash/CRC32/Dispatch.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent oracle on 51,024 warm profiles and an independent fresh-process control. The registered controls passed. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). The native comparison tests the selected backend against the independent polynomial oracle. The proof models dispatch and delegates arithmetic to the portable recurrence. Machine instructions and synchronization are outside scope. [Comparison](../../../../difftest/hash/crc32/dispatch/check.go) · [Reviewer control](../../../../difftest/hash/crc32/dispatch/review/main.go)

Evidence SHA-256: `d5c064fcea2ec987c8cf819bf2eaf278b07d35bd30735e7866065d4b97140ff4`
