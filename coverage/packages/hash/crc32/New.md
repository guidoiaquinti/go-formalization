# Independent review of `hash/crc32.New`

**Verdict: FAITHFUL**

The theorem initializes the CRC to zero, retains the table token, and sets IEEE initialized exactly for the shared IEEE pointer or an already warm state. The native control distinguishes an equal-content table at a different address. [Model](../../../../lean/GoLean/Hash/CRC32/NewClone.lean)

Pinned Go 1.27.0 darwin/arm64 matched the model and oracle. All eight cold and warm pointer profiles passed. Allocation independence is observed natively. The registered reviewer control passed. [Comparison](../../../../difftest/hash/crc32/new-clone/check.go) · [Reviewer control](../../../../difftest/hash/crc32/new-clone/review/main.go)

Evidence SHA-256: `7b5507b8c1c667b40ca422c66717038eeb94ed50a7be047a35758c7044b26d2e`
