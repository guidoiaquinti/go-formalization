# Independent review of `hash/crc32.tableSum`

**Verdict: FAITHFUL**

The proof fixes all 256 words in index order and their big-endian bytes before the portable IEEE recurrence. A nil table supplies an empty input. Reversing byte order broke the general proof. Go's selected IEEE implementation is exercised natively, with architecture equivalence outside the kernel proof. [Model](../../../../lean/GoLean/Hash/CRC32/TableSum.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent bit-by-bit oracle on four fixed table cases, 24 independently sampled full tables from PCG seeds (17,0), (103,0), and (2027,0), and 51,000 distinct generated tables from (17,1), (103,1), and (2027,1). The independent sparse-table control distinguished the big-endian result from a little-endian alternative. [Comparison](../../../../difftest/hash/crc32/table-sum/check.go) · [Reviewer control](../../../../difftest/hash/crc32/binary/review/main.go)

Evidence SHA-256: `52829ea5dafe1bfb58b7872fd944cb458c38b820250fabfdb92d3193ae2d3e77`
