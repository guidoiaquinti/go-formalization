# Independent review of `encoding/binary.littleEndian.PutUint32`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the first 4 bytes in little-endian order and preserves the suffix. A short view fails before writes, which distinguishes the initial bounds check from the varint put loop. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `cc238e7394f88d0c231f9550eec11319f9ab9f7d01d3d6baac3bbef352893b98`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `fdf3db0e358b9e9a83ac805a636274764f4757929d1d9e735c6b4b59bb51ef29`.


The independent review checked the explicit byte lanes against the pinned shifts. The success equation fixes every stored byte and preserves the destination suffix. The short-input proof fixes bounds failure before any write. The independently shifted oracle compares the complete backing view and its guards.

The pinned Go 1.27.0 darwin/arm64 comparison passed 65,715 boundary cases and 60,000 seeded cases. All 24 geometry controls per method passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianPut.lean) · [Comparison](../../../../difftest/encoding/binary/endian-put/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-put/review/main.go)

Previous evidence digest `7e32c9d71c75884680149d4cdaffe61984da4f8ff689d7b42feb004ca959b075`.

## Previous HOLLOW verdict

The short-view and successful-suffix equations hold if the successful prefix is written in the opposite endian order. They establish the bounds failure and suffix behavior but do not determine the first bytes of a successful write. The word 1 separates the orders because its nonzero byte belongs at index 0 of the 4-byte encoding. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 65,715 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checks the full backing region and panic class. All 24 independent geometry fixtures passed per method, including short views with unused capacity. [Model](../../../../lean/GoLean/Encoding/Binary/EndianPut.lean) · [Comparison](../../../../difftest/encoding/binary/endian-put/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-put/review/main.go)

Previous reviewed evidence digest `f6ab15dc1fa5371f1b95b630b41bdb5d4085d532143e0e3f932fe48d9a45d332`.

Previous evidence digest `c5c21e0dd06fd915cb89263d7f3957021b0b24a642cbef83762d2e9d52cd50b0`.
