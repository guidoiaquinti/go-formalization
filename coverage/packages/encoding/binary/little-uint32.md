# Independent review of `encoding/binary.littleEndian.Uint32`

**Verdict: FAITHFUL**

## Current revalidation

The proof reads exactly the first 4 bytes in little-endian order, ignores the suffix and distinguishes a short input. The native control checks asymmetric words and length boundaries. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `703cdc331a759c3c1d918f96feb8e0b8ac1cec081a7a0d2b11cdaa9bbbdeaa4c`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `7aa1180e84d279fdc88b5b2fe1016b4310fe1d91c7db7878256f782dc4bf9914`.


The independent review checked the exact positional weights against the disjoint bit lanes in the pinned source. The success equation covers every leading byte value and arbitrary trailing bytes. The separate short-input proof covers all shorter views. The bit-position Go oracle checks the value and runtime panic category.

The pinned Go 1.27.0 darwin/arm64 comparison passed 68,100 boundary cases and 60,000 seeded cases. All nine independent native and model fixtures passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianRead.lean) · [Comparison](../../../../difftest/encoding/binary/endian-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-read/review/main.go)

Previous evidence digest `3ce78676c25f29fb86696076c86b8b6acf55b7ce3c8439b5ddd528ec59bce645`.

## Previous HOLLOW verdict

The short-view and prefix-only equations hold for a getter that decodes the chosen prefix in the opposite endian order. They establish the bounds failure and suffix independence but do not determine the decoded word on a successful input. An input of `[1, 0, …]` with 4 bytes separates the two orders. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 68,100 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checks exact word values against a separate bit-position oracle. All nine independent native and model fixtures passed, including short inputs and unequal byte patterns. [Model](../../../../lean/GoLean/Encoding/Binary/EndianRead.lean) · [Comparison](../../../../difftest/encoding/binary/endian-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-read/review/main.go)

Previous reviewed evidence digest `4b1e6a1a261e8b5e6c8d728683b440dafe925e04ccaabd2096899344e607cc8d`.

Previous evidence digest `9d188cfa5a99237e387c6010ea1bf0d1782bc6f880ac55a3ab8832c20195ead9`.
