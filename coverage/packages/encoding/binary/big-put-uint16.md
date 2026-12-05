# Independent review of `encoding/binary.bigEndian.PutUint16`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the first 2 bytes in big-endian order and preserves the suffix. A short view fails before writes, which distinguishes the initial bounds check from the varint put loop. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `dc7249c929c61a92675548ed143215787eeaf56a17b953673ae6e5f7ea2f6576`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `8db6c1348b0fbb0555d9958171e4a5b66bcd44d257d245cc9dfc9379481026c5`.


The independent review checked the explicit byte lanes against the pinned shifts. The success equation fixes every stored byte and preserves the destination suffix. The short-input proof fixes bounds failure before any write. The independently shifted oracle compares the complete backing view and its guards.

The pinned Go 1.27.0 darwin/arm64 comparison passed 65,715 boundary cases and 60,000 seeded cases. All 24 geometry controls per method passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianPut.lean) · [Comparison](../../../../difftest/encoding/binary/endian-put/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-put/review/main.go)

Previous evidence digest `619f73c3c4449a49573b42e9737937d77cb74ce22b5b425cbd09c1ddd97ea479`.

## Previous HOLLOW verdict

The short-view and successful-suffix equations hold if the successful prefix is written in the opposite endian order. They establish the bounds failure and suffix behavior but do not determine the first bytes of a successful write. The word 1 separates the orders because its nonzero byte belongs at index 1 of the 2-byte encoding. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 65,715 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checks the full backing region and panic class. All 24 independent geometry fixtures passed per method, including short views with unused capacity. [Model](../../../../lean/GoLean/Encoding/Binary/EndianPut.lean) · [Comparison](../../../../difftest/encoding/binary/endian-put/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-put/review/main.go)

Previous reviewed evidence digest `3e38dab4bb22955de929a20b2d4dc685ab276553359de357bfe70fe621f0962a`.

Previous evidence digest `10219aef766f17ceb1e437cf2cf8967294d9d36be5bea4e41747ec5f9760883e`.
