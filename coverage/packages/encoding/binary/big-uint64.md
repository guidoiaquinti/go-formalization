# Independent review of `encoding/binary.bigEndian.Uint64`

**Verdict: FAITHFUL**

## Current revalidation

The proof reads exactly the first 8 bytes in big-endian order, ignores the suffix and distinguishes a short input. The native control checks asymmetric words and length boundaries. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `61ad66738c7feeacc75563f772d2d042f77c8c033adbeefce1669c8b9f683514`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `37606de1a98d509c9521b3f2339f9ee378c871f86d7fc81998fc28a8129dd6b3`.


The independent review checked the exact positional weights against the disjoint bit lanes in the pinned source. The success equation covers every leading byte value and arbitrary trailing bytes. The separate short-input proof covers all shorter views. The bit-position Go oracle checks the value and runtime panic category.

The pinned Go 1.27.0 darwin/arm64 comparison passed 68,100 boundary cases and 60,000 seeded cases. All nine independent native and model fixtures passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianRead.lean) · [Comparison](../../../../difftest/encoding/binary/endian-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-read/review/main.go)

Previous evidence digest `f0a9dc6ab59a99dbbea92b0cc8738c215f443c50b2ed8de5dedb118b18f904e9`.

## Previous HOLLOW verdict

The short-view and prefix-only equations hold for a getter that decodes the chosen prefix in the opposite endian order. They establish the bounds failure and suffix independence but do not determine the decoded word on a successful input. An input of `[1, 0, …]` with 8 bytes separates the two orders. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 68,100 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checks exact word values against a separate bit-position oracle. All nine independent native and model fixtures passed, including short inputs and unequal byte patterns. [Model](../../../../lean/GoLean/Encoding/Binary/EndianRead.lean) · [Comparison](../../../../difftest/encoding/binary/endian-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-read/review/main.go)

Previous reviewed evidence digest `c99d48c3ea1e015218ca863415534974461bf3bd970810be877e9d553246f303`.

Previous evidence digest `2cb0ece7d327de00102c3d37ac179c9266e605ad977e722b72ab47971f609bb1`.
