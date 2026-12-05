# Independent review of `hash/crc32.digest.Sum`

**Verdict: FAITHFUL**

The source reads the checksum before appending four big-endian bytes. The Lean model preserves the old backing on growth and tracks exact-fit reuse. Independent checks distinguish big-endian order, exact-fit reuse, growth with unchanged old backing and nil panic before a backing write. Requiring strictly more spare capacity fails sum_exactFit.

The shared comparison covers 51,264 profiles per method on Go 1.27.0 darwin/arm64. Sampled inputs use PCG seeds (17,0), (103,0), and (2027,0), alongside a nil receiver, all one-byte words, and seven word boundaries. Run the independent overlay with `go run ./difftest/hash/crc32/state/review`. The claim covers projected receiver state and buffer behavior. The update algorithm is outside scope.

Evidence SHA-256: `bd735cb841ec58cfd9f0df2d19ca6e23b3c814b4acaa23a4923d97c87ceb7506`
