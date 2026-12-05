# Independent review of `encoding/binary.littleEndian.AppendUint32`

**Verdict: FAITHFUL**

## Current revalidation

The layout and backing proofs fix the 4 appended little-endian bytes and distinguish spare-capacity reuse from reallocation. The native control checks asymmetric words and both backing cases. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `4f91ffac745ef801bb840ad13723e38b56c51e6b61296b0cccf920a94b9a9fbe`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `b5cf88f84d80c31ceca031a6839235dfc0f29d9155bb61427e022ba7f54502cf`.


The independent review checked the exact ordered output lanes, original prefix, reuse decision, and old backing state in both branches. The layout theorem also characterizes the untouched spare tail when reusing the array. The bit-position and copying oracle checks the complete output and backing state across nil, capacity-bounded and unaligned views.

The pinned Go 1.27.0 darwin/arm64 comparison passed 65,649 boundary cases and 60,000 seeded cases. All 18 layout and alias fixtures and 12 native nil and empty fixtures passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianAppend.lean) · [Comparison](../../../../difftest/encoding/binary/endian-append/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-append/review/main.go)

Previous evidence digest `6930d4e87e430c1ebf6fdf86f71b700132c355ff3e3d8b609d29d9c7c2e2f2f7`.

## Previous HOLLOW verdict

The reuse and detached-backing equations hold even if the appended bytes have the opposite endian order. They do not determine the returned bytes or the bytes written into reused storage. The word 1 separates the orders because its nonzero byte belongs at index 0 of the 4-byte encoding. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 65,649 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checked exact bytes, identity of reused backing, and the complete original region. The 18 layout and alias fixtures and 12 native nil and empty fixtures passed. [Model](../../../../lean/GoLean/Encoding/Binary/EndianAppend.lean) · [Comparison](../../../../difftest/encoding/binary/endian-append/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-append/review/main.go)

Previous reviewed evidence digest `2da0da6989bb5071d856dcf8455542aa3a2b8ebfbde1173290050226f5520a67`.

Previous evidence digest `7aff3d695e8655d24cfe148a60bdf99245b0a6fca2c1d568929e8bfdcb58038c`.
