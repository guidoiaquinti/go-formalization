# Independent review of `hash/crc32.slicingMakeTable`

**Verdict: FAITHFUL**

The proof fixes each indexed result as the base reflected remainder advanced by a zero byte for each prior row. The control checks fresh storage and distinguishes copying row zero into later rows. [Model](../../../../lean/GoLean/Hash/CRC32/TableBuild.lean)

Pinned Go 1.27.0 darwin/arm64 matched the model and oracle. All 419,840 indexed results passed. The replay used 205 polynomials, including seven fixed and 66 per PCG seed (17,0), (103,0), and (2027,0). The registered reviewer control passed. [Comparison](../../../../difftest/hash/crc32/table-build/check.go) · [Reviewer control](../../../../difftest/hash/crc32/table-build/control/main.go)

Evidence SHA-256: `3edd4ad4a68db7fcb297769e341ebfc6dd58d3f0e70ae2e58733719b23b750d0`
