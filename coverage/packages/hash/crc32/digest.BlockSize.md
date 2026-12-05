# Independent review of `hash/crc32.digest.BlockSize`

**Verdict: FAITHFUL**

The source returns the constant one without dereferencing the receiver. The Lean theorem applies to absent and present receivers. The independent control exercises both and checks the present state is unchanged. Substituting four fails blockSize_fixed.

The shared comparison covers 51,264 profiles per method on Go 1.27.0 darwin/arm64. Sampled inputs use PCG seeds (17,0), (103,0), and (2027,0), alongside a nil receiver, all one-byte words, and seven word boundaries. Run the independent overlay with `go run ./difftest/hash/crc32/state/review`. The claim covers projected receiver state and buffer behavior. The update algorithm is outside scope.

Evidence SHA-256: `8e6f7be3be5375a197096aaa1fcfd348833bf20992222632bfc03c318a720913`
