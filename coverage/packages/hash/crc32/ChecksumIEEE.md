# Independent review of `hash/crc32.ChecksumIEEE`

**Verdict: FAITHFUL**

The proof initializes IEEE, starts from zero and uses the same modeled IEEE recurrence. Native Go exercises the selected IEEE backend. [Model](../../../../lean/GoLean/Hash/CRC32/Dispatch.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent oracle on 51,024 warm profiles and a cold case. The registered controls passed. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). The native comparison tests the selected backend against the independent polynomial oracle. The proof models dispatch and delegates arithmetic to the portable recurrence. Machine instructions and synchronization are outside scope. [Comparison](../../../../difftest/hash/crc32/dispatch/check.go) · [Reviewer control](../../../../difftest/hash/crc32/dispatch/review/main.go)

Evidence SHA-256: `60151ccfaa62e674e6e713cd02cf0e96176021b5d6f5be50317673c1b4dcc0e7`
