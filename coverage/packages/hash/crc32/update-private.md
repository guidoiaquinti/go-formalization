# Independent review of `hash/crc32.update`

**Verdict: FAITHFUL**

The proof distinguishes both IEEE initialization policies, preserves the readiness flags for other pointers, and selects warmed Castagnoli only by its actual table identity. An equal-content copy follows the generic path. The native control distinguishes routes by observing delegated calls. [Model](../../../../lean/GoLean/Hash/CRC32/Dispatch.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent oracle on 102,048 warm profiles split across both initialization policies, plus applicable cold cases. The registered controls passed. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). The native comparison tests the selected backend against the independent polynomial oracle. The proof models dispatch and delegates arithmetic to the portable recurrence. Machine instructions and synchronization are outside scope. [Comparison](../../../../difftest/hash/crc32/dispatch/check.go) · [Reviewer control](../../../../difftest/hash/crc32/dispatch/review/main.go)

Evidence SHA-256: `9b2e545bfd3bb9086d7d7337e2cbb70732dc6af8710fc88ad35be014bddf49ec`
