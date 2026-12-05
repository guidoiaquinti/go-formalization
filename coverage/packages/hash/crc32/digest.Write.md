# Independent review of `hash/crc32.digest.Write`

**Verdict: FAITHFUL**

The proof uses the no-initialization policy and updates the accumulator only after the checksum returns. The new state retains the original table and reports the byte count without error. The native control observes a cold raw receiver panic and verifies the state remains unchanged. [Model](../../../../lean/GoLean/Hash/CRC32/Dispatch.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent oracle on 51,024 warm profiles and cold and nil receiver cases. The registered controls passed. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). The native comparison tests the selected backend against the independent polynomial oracle. The proof models dispatch and delegates arithmetic to the portable recurrence. Machine instructions and synchronization are outside scope. [Comparison](../../../../difftest/hash/crc32/dispatch/check.go) · [Reviewer control](../../../../difftest/hash/crc32/dispatch/review/main.go)

Evidence SHA-256: `87855e59a52b8386b1859e8a93542aba31fe7c3528cbda35b2a9d1e359dc1bb6`
