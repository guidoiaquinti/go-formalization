# Independent review of `hash/crc32.simpleUpdate`

**Verdict: FAITHFUL**

The source complements the initial word, folds table lookups indexed by the low byte XOR input byte, and complements the result. The Lean theorems characterize empty input, missing-table panic, the single-byte transition, and composition for arbitrary indexed tables. Separate native controls use two hand-selected entries and a nonzero starting word, check split-call equivalence, verify table and input preservation, and distinguish empty from nonempty input with a nil table. Removing the initial complement failed the transition proof and the independent two-byte result.

The shared comparison covers 52,792 table profiles and 52,797 update profiles on Go 1.27.0 darwin/arm64. The boundary domain exhausts all byte indices for seven fixed polynomials. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). Lean checks a sampled entry per additional polynomial while Go checks all entries. Run the independent overlay with `go run ./difftest/hash/crc32/generic/review`.

Evidence SHA-256: `483e10514f8fb953dfc3ccfaf642160b0c7ee0cdc6a9bd1b1e5e6572424a03dc`
