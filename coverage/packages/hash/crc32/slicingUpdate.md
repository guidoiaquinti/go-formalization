# Independent review of `hash/crc32.slicingUpdate`

**Verdict: FAITHFUL**

The source-shaped proof fixes the 16-byte threshold, exact count of eight-byte groups, lane selection, and byte tail. Empty input returns the initial CRC even with a nil table. The indexed Go oracle independently checks little-endian packing. Distinct-row controls reject moving the cutoff and slicing the final eight bytes. [Model](../../../../lean/GoLean/Hash/CRC32/SlicingUpdate.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent oracle on 51,094 profiles, including 94 boundaries and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The registered controls passed. Panic payload, allocation and concurrent effects are outside scope. [Comparison](../../../../difftest/hash/crc32/slicing-update/check.go) · [Reviewer control](../../../../difftest/hash/crc32/slicing-update/control/main.go)

Evidence SHA-256: `161fd90c132eaa2c4ea30348d25addcb1f1c87be2af944ca69b7fbbb7445bd80`
