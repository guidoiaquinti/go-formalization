# Independent review of `encoding/binary.littleEndian.AppendUint64`

**Verdict: FAITHFUL**

## Current revalidation

The layout and backing proofs fix the 8 appended little-endian bytes and distinguish spare-capacity reuse from reallocation. The native control checks asymmetric words and both backing cases. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `b014c4a05595a8343136f1ddbf8f0bd90cd6bd3e7062c54dced0a046457385fa`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `a10aa31b5bd6d31c79779b84117a5321b56938dec63b2b8c167b5160fe955d74`.


The independent review checked the exact ordered output lanes, original prefix, reuse decision, and old backing state in both branches. The layout theorem also characterizes the untouched spare tail when reusing the array. The bit-position and copying oracle checks the complete output and backing state across nil, capacity-bounded and unaligned views.

The pinned Go 1.27.0 darwin/arm64 comparison passed 65,649 boundary cases and 60,000 seeded cases. All 18 layout and alias fixtures and 12 native nil and empty fixtures passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianAppend.lean) · [Comparison](../../../../difftest/encoding/binary/endian-append/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-append/review/main.go)

Previous evidence digest `fcea99b339310d595da65028bfcf3fe4757b3a34089ea0be2981ca624eefcde8`.

## Previous HOLLOW verdict

The reuse and detached-backing equations hold even if the appended bytes have the opposite endian order. They do not determine the returned bytes or the bytes written into reused storage. The word 1 separates the orders because its nonzero byte belongs at index 0 of the 8-byte encoding. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 65,649 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checked exact bytes, identity of reused backing, and the complete original region. The 18 layout and alias fixtures and 12 native nil and empty fixtures passed. [Model](../../../../lean/GoLean/Encoding/Binary/EndianAppend.lean) · [Comparison](../../../../difftest/encoding/binary/endian-append/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-append/review/main.go)

Previous reviewed evidence digest `4eb6493c1c60ae759973776e92ba0a93b26f60c083965f262b07ec3ec20fbd1a`.

Previous evidence digest `0577d74a42128590a77264a556a7b46e9c2ada216c6138edb230be1fc808b03d`.
