# Independent review of `hash/crc64.tableSum`

**Verdict: FAITHFUL**

The general equation serializes every table word in index order as eight big-endian digits and applies ISO CRC-64. The nil equation gives zero for empty input. The reviewer independently checked the sparse-table golden checksum and that a little-endian serialization produces a different checksum. The executable materializes the predefined slicing tables and checks for a ninth byte before slicing. Both transformations have Lean equality proofs. [Model](../../../../lean/GoLean/Hash/Crc64/Binary.lean)

Pinned Go 1.27.0 darwin/arm64 agreed with the independent bit-by-bit oracle and compiled Lean over four fixed table cases, 24 independently sampled full tables, and 51,000 distinct generated tables. PCG seeds (17,0), (103,0), and (2027,0) provide the full-table samples, and seeds (17,1), (103,1), and (2027,1) drive the compact generator. The sampled seeds are deduplicated and produce distinct first table words. The claim excludes allocation identity and resource exhaustion. [Comparison](../../../../difftest/hash/crc64/binary/check.go) · [Reviewer control](../../../../difftest/hash/crc64/binary/control/main.go)

Evidence SHA-256: `ab0f7bfef17fb14d15c5088000e216e0eb4b521b233a667b79f488e89ff4faa1`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
