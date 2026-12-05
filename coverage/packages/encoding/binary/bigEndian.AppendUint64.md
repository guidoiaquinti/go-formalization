# Independent review of `encoding/binary.bigEndian.AppendUint64`

**Verdict: FAITHFUL**

## Current revalidation

The layout and backing proofs fix the 8 appended big-endian bytes and distinguish spare-capacity reuse from reallocation. The native control checks asymmetric words and both backing cases. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `8980643b4dc84e68fe5b6e19277809e80327faf12054de9628a3c67edc136494`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `a7730f296315b6b8b9f77b129189ce052232e5675327ec129c6899b99600aefc`.


The independent review checked the exact ordered output lanes, original prefix, reuse decision, and old backing state in both branches. The layout theorem also characterizes the untouched spare tail when reusing the array. The bit-position and copying oracle checks the complete output and backing state across nil, capacity-bounded and unaligned views.

The pinned Go 1.27.0 darwin/arm64 comparison passed 65,649 boundary cases and 60,000 seeded cases. All 18 layout and alias fixtures and 12 native nil and empty fixtures passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianAppend.lean) · [Comparison](../../../../difftest/encoding/binary/endian-append/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-append/review/main.go)

Previous evidence digest `1423fd3a1994e64d64e1daa8605ec205e2c48b724ab9b6c2186981a555d0bcfc`.

## Previous HOLLOW verdict

The reuse and detached-backing equations hold even if the appended bytes have the opposite endian order. They do not determine the returned bytes or the bytes written into reused storage. The word 1 separates the orders because its nonzero byte belongs at index 7 of the 8-byte encoding. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 65,649 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checked exact bytes, identity of reused backing, and the complete original region. The 18 layout and alias fixtures and 12 native nil and empty fixtures passed. [Model](../../../../lean/GoLean/Encoding/Binary/EndianAppend.lean) · [Comparison](../../../../difftest/encoding/binary/endian-append/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-append/review/main.go)

Previous reviewed evidence digest `348a0b4be3649e1ca8ccf9be2f79f3f28c221b89c9ae343029b547b504dfc759`.

Previous evidence digest `a1aca74c7bbabf80e50568f9010411d7119e7d979ea2c416b61d32c7b4f47419`.
