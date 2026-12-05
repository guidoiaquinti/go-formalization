# Independent review of `encoding/binary.bigEndian.Uint16`

**Verdict: FAITHFUL**

## Current revalidation

The proof reads exactly the first 2 bytes in big-endian order, ignores the suffix and distinguishes a short input. The native control checks asymmetric words and length boundaries. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `0620c109f076be29f1704a02a63c994e9f5db2159e67c081252fad960dc9ebee`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `c98e1cfb629b3b882ee927c014c4fd3ead473d73a704245fc783cabb3a19939b`.


The independent review checked the exact positional weights against the disjoint bit lanes in the pinned source. The success equation covers every leading byte value and arbitrary trailing bytes. The separate short-input proof covers all shorter views. The bit-position Go oracle checks the value and runtime panic category.

The pinned Go 1.27.0 darwin/arm64 comparison passed 68,100 boundary cases and 60,000 seeded cases. All nine independent native and model fixtures passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianRead.lean) · [Comparison](../../../../difftest/encoding/binary/endian-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-read/review/main.go)

Previous evidence digest `9848d57a320b5bf70d0ca451c7c53635b2ee8954415f834d4a8cd2d994c5a616`.

## Previous HOLLOW verdict

The short-view and prefix-only equations hold for a getter that decodes the chosen prefix in the opposite endian order. They establish the bounds failure and suffix independence but do not determine the decoded word on a successful input. An input of `[1, 0]` with 2 bytes separates the two orders. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 68,100 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checks exact word values against a separate bit-position oracle. All nine independent native and model fixtures passed, including short inputs and unequal byte patterns. [Model](../../../../lean/GoLean/Encoding/Binary/EndianRead.lean) · [Comparison](../../../../difftest/encoding/binary/endian-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-read/review/main.go)

Previous reviewed evidence digest `8f515787716ff23fd707a137c49fad5057c4b2792440b16bfa3027f28da3c08e`.

Previous evidence digest `be5ee736e63699b2d2e2878d289728574d58dd8bca0436bc629e173f1d570eb8`.
