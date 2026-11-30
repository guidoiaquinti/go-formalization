# Independent review of `math/big.nat.trunc`

**Verdict: FAITHFUL**

Evidence SHA-256: `7a0f133aae0a9ca20688b9b8978e4f13cf5fd24df5c59895847e3f5d5b0aeca1`

Reviewed pinned Go 1.27.0 `src/math/big/nat.go:569`. The Go word-count cutoff copies the retained prefix, masks any partial final word, and normalizes the resulting slice. The model projects the value modulo two to the width, with a result strictly below that modulus. Native checks require a canonical slice, including empty for zero, for a disjoint receiver and exact in-place use. The control includes dirty preallocated disjoint storage and truncation at and just above 64 bits.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/math/big/mod2` compared 1,216 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/math/big/mod2/review` passed eleven independent exact comparisons and rejected eleven altered outcomes. Its additional native fixtures check the dirty-receiver and shared-input cases. Capacity and unused backing words are outside scope. [Independent control](../../../../difftest/math/big/mod2/review/main.go)
