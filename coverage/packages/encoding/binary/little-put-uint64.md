# Independent review of `encoding/binary.littleEndian.PutUint64`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the first 8 bytes in little-endian order and preserves the suffix. A short view fails before writes, which distinguishes the initial bounds check from the varint put loop. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `8d5ee1a65cb5bb00fe7d7d8d0a97424dc0dd665f6bf5d320e5e66ede26ab3895`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `3647cc703e4723ee91a1f2fff3754b86b3c4720c36ad1e58520ab37b570b1e41`.


The independent review checked the explicit byte lanes against the pinned shifts. The success equation fixes every stored byte and preserves the destination suffix. The short-input proof fixes bounds failure before any write. The independently shifted oracle compares the complete backing view and its guards.

The pinned Go 1.27.0 darwin/arm64 comparison passed 65,715 boundary cases and 60,000 seeded cases. All 24 geometry controls per method passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianPut.lean) · [Comparison](../../../../difftest/encoding/binary/endian-put/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-put/review/main.go)

Previous evidence digest `eb984632c5ef9b0db49b1e06cc4376afae02fdc32fb469479d515036275c87c6`.

## Previous HOLLOW verdict

The short-view and successful-suffix equations hold if the successful prefix is written in the opposite endian order. They establish the bounds failure and suffix behavior but do not determine the first bytes of a successful write. The word 1 separates the orders because its nonzero byte belongs at index 0 of the 8-byte encoding. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 65,715 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checks the full backing region and panic class. All 24 independent geometry fixtures passed per method, including short views with unused capacity. [Model](../../../../lean/GoLean/Encoding/Binary/EndianPut.lean) · [Comparison](../../../../difftest/encoding/binary/endian-put/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-put/review/main.go)

Previous reviewed evidence digest `2276e4602ca6ff99395f1d0da8cce61a327c4a82a1bd726a758566935949a09d`.

Previous evidence digest `a3ee2acf527f5ffa79f2e84f9011a16604e2c4d8e24b78dcb1fe49a2fb109a8f`.
