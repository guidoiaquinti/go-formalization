# Independent review of `encoding/binary.littleEndian.PutUint16`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the first 2 bytes in little-endian order and preserves the suffix. A short view fails before writes, which distinguishes the initial bounds check from the varint put loop. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `2c1d7a2d34ab65c05ec9c0f2029d14d027edc45b7a579565df5c2caefecfc1b0`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `e19b24e07546fd1621f2e2d55963375b15fb9cf7f0e40e4408c44746366240be`.


The independent review checked the explicit byte lanes against the pinned shifts. The success equation fixes every stored byte and preserves the destination suffix. The short-input proof fixes bounds failure before any write. The independently shifted oracle compares the complete backing view and its guards.

The pinned Go 1.27.0 darwin/arm64 comparison passed 65,715 boundary cases and 60,000 seeded cases. All 24 geometry controls per method passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianPut.lean) · [Comparison](../../../../difftest/encoding/binary/endian-put/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-put/review/main.go)

Previous evidence digest `7d7a67e4814bea4bbdc62f50160a3c873718791fd09f0146454960fcf109dc89`.

## Previous HOLLOW verdict

The short-view and successful-suffix equations hold if the successful prefix is written in the opposite endian order. They establish the bounds failure and suffix behavior but do not determine the first bytes of a successful write. The word 1 separates the orders because its nonzero byte belongs at index 0 of the 2-byte encoding. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 65,715 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checks the full backing region and panic class. All 24 independent geometry fixtures passed per method, including short views with unused capacity. [Model](../../../../lean/GoLean/Encoding/Binary/EndianPut.lean) · [Comparison](../../../../difftest/encoding/binary/endian-put/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-put/review/main.go)

Previous reviewed evidence digest `bde3cdb45696209e3799ff37fa4646f22acfe135c49e879a24ee030d8b115758`.

Previous evidence digest `09798ce87b79df0b6e354a91f70aa3fdee033da1364f9e3a2f8b2aa39545701e`.
