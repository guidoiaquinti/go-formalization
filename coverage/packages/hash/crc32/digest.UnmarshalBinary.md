# Independent review of `hash/crc32.digest.UnmarshalBinary`

**Verdict: FAITHFUL**

The positional proof fixes marker-before-size-before-table validation, unchanged CRC on rejection, and assignment from the final four big-endian bytes on success. Controls cover mixed errors, absent and short marker, and acceptance for an equal-content table at a distinct address. [Model](../../../../lean/GoLean/Hash/CRC32/Binary.lean)

Pinned Go 1.27.0 darwin/arm64 matched the model and oracle. The replay passed 51,004 framing profiles, including 17,000 per PCG seed (17,0), (103,0), and (2027,0). Allocation, backing aliasing, and nil receivers are outside the claim. The registered reviewer control passed. [Comparison](../../../../difftest/hash/crc32/binary/check.go) · [Reviewer control](../../../../difftest/hash/crc32/binary/review/main.go)

Evidence SHA-256: `6904fdaf02cb418db4932c4507b893abc8e7d0830562f4c065b849ab720fe4bf`
