# Independent review of `hash/crc32.simpleMakeTable`

**Verdict: FAITHFUL**

The pinned source allocates a table and applies eight reflected shift and conditional XOR steps to each byte. The model represents entries by a function and proves the zero and top-bit entries. Native checks compare every entry and require distinct results from paired calls. The independent asymmetric-polynomial control also checks entries 0x01, 0x80, and 0xa5. A seven-step mutant failed the top-bit theorem and the independent 0x01 assertion.

The shared comparison covers 52,792 table profiles and 52,797 update profiles on Go 1.27.0 darwin/arm64. The boundary domain exhausts all byte indices for seven fixed polynomials. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). Lean checks a sampled entry per additional polynomial while Go checks all entries. Run the independent overlay with `go run ./difftest/hash/crc32/generic/review`.

Evidence SHA-256: `753b76d164245581431f0b11ec1bcaa4f5c468a1578a70268cfd3219f953559a`
