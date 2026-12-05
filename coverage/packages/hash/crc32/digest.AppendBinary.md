# Independent review of `hash/crc32.digest.AppendBinary`

**Verdict: FAITHFUL**

The theorem gives the exact input prefix followed by the version marker, the table checksum, and the accumulator in big-endian order. Native fixtures capture the prefix before calling the method, including when spare capacity permits reuse. [Model](../../../../lean/GoLean/Hash/CRC32/Binary.lean)

Pinned Go 1.27.0 darwin/arm64 matched the model and oracle. The replay passed 51,004 framing profiles, including 17,000 per PCG seed (17,0), (103,0), and (2027,0). Allocation, backing aliasing, and nil receivers are outside the claim. The registered reviewer control passed. [Comparison](../../../../difftest/hash/crc32/binary/check.go) · [Reviewer control](../../../../difftest/hash/crc32/binary/review/main.go)

Evidence SHA-256: `fc30526c50f76b32ee6106ba2455ffe7cf7ffec617274076872df8b681faf3e4`
