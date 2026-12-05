# Independent review of `hash/crc32.digest.Sum32`

**Verdict: FAITHFUL**

The source dereferences the stored checksum word directly. The Lean model returns the raw word, and the fixtures check that the word and table are unchanged after the call. The independent control uses 0x80ff001a, which distinguishes word truncation. Returning only the high half fails sum32_rawWord.

The shared comparison covers 51,264 profiles per method on Go 1.27.0 darwin/arm64. Sampled inputs use PCG seeds (17,0), (103,0), and (2027,0), alongside a nil receiver, all one-byte words, and seven word boundaries. Run the independent overlay with `go run ./difftest/hash/crc32/state/review`. The claim covers projected receiver state and buffer behavior. The update algorithm is outside scope.

Evidence SHA-256: `66282cf3733924e2e32fe146c82524341266eba6767c1bc6d4d1d3d13c6309d9`
