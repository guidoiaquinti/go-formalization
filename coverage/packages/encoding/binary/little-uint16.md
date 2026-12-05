# Independent review of `encoding/binary.littleEndian.Uint16`

**Verdict: FAITHFUL**

## Current revalidation

The proof reads exactly the first 2 bytes in little-endian order, ignores the suffix and distinguishes a short input. The native control checks asymmetric words and length boundaries. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `00a83bcf2efde7841c35c706d492eb0773bdbf3c18b9fda80fecc86fdf488e58`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `ad2ce4476c4956ded829e970864ddbed3e03d0caf00b8ff7e8d71921a77c60d0`.


The independent review checked the exact positional weights against the disjoint bit lanes in the pinned source. The success equation covers every leading byte value and arbitrary trailing bytes. The separate short-input proof covers all shorter views. The bit-position Go oracle checks the value and runtime panic category.

The pinned Go 1.27.0 darwin/arm64 comparison passed 68,100 boundary cases and 60,000 seeded cases. All nine independent native and model fixtures passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianRead.lean) · [Comparison](../../../../difftest/encoding/binary/endian-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-read/review/main.go)

Previous evidence digest `78d3849dfc4a000ef2c82d63bd682bc71de05a496ff208d81be1b4ece7bd1d0c`.

## Previous HOLLOW verdict

The short-view and prefix-only equations hold for a getter that decodes the chosen prefix in the opposite endian order. They establish the bounds failure and suffix independence but do not determine the decoded word on a successful input. An input of `[1, 0]` with 2 bytes separates the two orders. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 68,100 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checks exact word values against a separate bit-position oracle. All nine independent native and model fixtures passed, including short inputs and unequal byte patterns. [Model](../../../../lean/GoLean/Encoding/Binary/EndianRead.lean) · [Comparison](../../../../difftest/encoding/binary/endian-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-read/review/main.go)

Previous reviewed evidence digest `427c87b7fa1d99ffaf0fcdaecd72fd0c4ef46c2f4290f0409730721a2b1d9e3b`.

Previous evidence digest `c672650eb749b3ac26b433238dacd6c0c9c4ce1f42fc5a5723af7f422c2a7ff2`.
