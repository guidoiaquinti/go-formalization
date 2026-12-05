# Independent review of `hash/crc32.digest.MarshalBinary`

**Verdict: FAITHFUL**

The theorem specifies the frame with no initial prefix. Controls check both custom and nil table pointers, exact bytes and unchanged receiver. [Model](../../../../lean/GoLean/Hash/CRC32/Binary.lean)

Pinned Go 1.27.0 darwin/arm64 matched the model and oracle. The replay passed 51,004 framing profiles, including 17,000 per PCG seed (17,0), (103,0), and (2027,0). Allocation, backing aliasing, and nil receivers are outside the claim. The registered reviewer control passed. [Comparison](../../../../difftest/hash/crc32/binary/check.go) · [Reviewer control](../../../../difftest/hash/crc32/binary/review/main.go)

Evidence SHA-256: `d352a4a51ab36a328639df576a818bfe4e61e6fad98bd3b59d176d98c95b2a92`
