# Independent review of `hash/crc32.MakeTable`

**Verdict: FAITHFUL**

The pinned source returns the shared IEEE or Castagnoli table for its exact polynomial and creates a fresh reflected table otherwise. The Lean model proves the three selection tags and delegates table contents to the reflected function. Native checks compare pointer identity and every table entry. The independent control confirms both actual cache pointers and fresh custom allocations without mutating global state. Choosing the IEEE tag for Castagnoli failed the dispatch theorem and the independent tag check.

The shared comparison covers 52,792 table profiles and 52,797 update profiles on Go 1.27.0 darwin/arm64. The boundary domain exhausts all byte indices for seven fixed polynomials. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). Lean checks a sampled entry per additional polynomial while Go checks all entries. Run the independent overlay with `go run ./difftest/hash/crc32/generic/review`.

Evidence SHA-256: `2a85d1c67267eea3369ec543c64fce90ec842336f7f463b1a43b7034112f572d`
