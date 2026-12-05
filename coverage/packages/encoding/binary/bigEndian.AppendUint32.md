# Independent review of `encoding/binary.bigEndian.AppendUint32`

**Verdict: FAITHFUL**

## Current revalidation

The layout and backing proofs fix the 4 appended big-endian bytes and distinguish spare-capacity reuse from reallocation. The native control checks asymmetric words and both backing cases. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `386fd88f30174137651ee70c0305adc20e3c5965ed618a676050fa8437632655`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `fe65c9581a009650f3c1a18980e6eb6cc13a6348f55bef139f9c106a062e5c36`.


The independent review checked the exact ordered output lanes, original prefix, reuse decision, and old backing state in both branches. The layout theorem also characterizes the untouched spare tail when reusing the array. The bit-position and copying oracle checks the complete output and backing state across nil, capacity-bounded and unaligned views.

The pinned Go 1.27.0 darwin/arm64 comparison passed 65,649 boundary cases and 60,000 seeded cases. All 18 layout and alias fixtures and 12 native nil and empty fixtures passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianAppend.lean) · [Comparison](../../../../difftest/encoding/binary/endian-append/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-append/review/main.go)

Previous evidence digest `0b1117b82e131b5128c968a30a6c47763f5f324e2a28531d2b2cef9783c264ef`.

## Previous HOLLOW verdict

The reuse and detached-backing equations hold even if the appended bytes have the opposite endian order. They do not determine the returned bytes or the bytes written into reused storage. The word 1 separates the orders because its nonzero byte belongs at index 3 of the 4-byte encoding. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 65,649 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checked exact bytes, identity of reused backing, and the complete original region. The 18 layout and alias fixtures and 12 native nil and empty fixtures passed. [Model](../../../../lean/GoLean/Encoding/Binary/EndianAppend.lean) · [Comparison](../../../../difftest/encoding/binary/endian-append/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-append/review/main.go)

Previous reviewed evidence digest `d03a766f1631ba5070e32f13a2c653cab7204537c7197c206dabd52b6ca8f138`.

Previous evidence digest `33c625bc5ef08214522a07564140ddf842b20769359cf5ce6ec4c59e8d1dd8c7`.
