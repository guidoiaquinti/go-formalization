# Independent review of `hash/crc32.NewIEEE`

**Verdict: FAITHFUL**

The theorem fixes the zero accumulator, predefined table pointer token and initialized state. The direct cold and warm controls verify these effects and independent receivers. [Model](../../../../lean/GoLean/Hash/CRC32/NewClone.lean)

Pinned Go 1.27.0 darwin/arm64 matched the model and oracle. The warm differential profile and both cold and warm controls passed. Architecture-specific implementation and synchronization are outside scope. The registered reviewer control passed. [Comparison](../../../../difftest/hash/crc32/new-clone/check.go) · [Reviewer control](../../../../difftest/hash/crc32/new-clone/review/main.go)

Evidence SHA-256: `c00b50c741a6da15c1a5a60da7ea199faf55d7d7631ca29eaf2c1f279cfd73e2`
