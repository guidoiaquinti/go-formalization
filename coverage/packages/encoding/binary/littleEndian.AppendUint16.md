# Independent review of `encoding/binary.littleEndian.AppendUint16`

**Verdict: FAITHFUL**

## Current revalidation

The layout and backing proofs fix the 2 appended little-endian bytes and distinguish spare-capacity reuse from reallocation. The native control checks asymmetric words and both backing cases. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `26994093209120d2408dbdbec70fa19d9e4c28dbb0add7dab6e4e64f952662aa`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `2babefb015fb12e63efc61b974f21d44c29d4a5c3065a0a4f7ee8f0f4a76f7ab`.


The independent review checked the exact ordered output lanes, original prefix, reuse decision, and old backing state in both branches. The layout theorem also characterizes the untouched spare tail when reusing the array. The bit-position and copying oracle checks the complete output and backing state across nil, capacity-bounded and unaligned views.

The pinned Go 1.27.0 darwin/arm64 comparison passed 65,649 boundary cases and 60,000 seeded cases. All 18 layout and alias fixtures and 12 native nil and empty fixtures passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianAppend.lean) · [Comparison](../../../../difftest/encoding/binary/endian-append/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-append/review/main.go)

Previous evidence digest `fbb48397dedd4703aa034e8740034222038bc85238eb805cee579a2757427653`.

## Previous HOLLOW verdict

The reuse and detached-backing equations hold even if the appended bytes have the opposite endian order. They do not determine the returned bytes or the bytes written into reused storage. The word 1 separates the orders because its nonzero byte belongs at index 0 of the 2-byte encoding. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 65,649 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checked exact bytes, identity of reused backing, and the complete original region. The 18 layout and alias fixtures and 12 native nil and empty fixtures passed. [Model](../../../../lean/GoLean/Encoding/Binary/EndianAppend.lean) · [Comparison](../../../../difftest/encoding/binary/endian-append/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-append/review/main.go)

Previous reviewed evidence digest `6ff2b60b9dd012891366e730f301563eabf96bea0659cac11d16eb1ae89655ff`.

Previous evidence digest `4289ade9e157629138470091056ec42f695a8f956fa0297540c08014a978789c`.
