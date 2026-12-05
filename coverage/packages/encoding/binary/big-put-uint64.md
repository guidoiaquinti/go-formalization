# Independent review of `encoding/binary.bigEndian.PutUint64`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the first 8 bytes in big-endian order and preserves the suffix. A short view fails before writes, which distinguishes the initial bounds check from the varint put loop. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `da0297a5c14aab2a5222ceea91734ab621cea7858521beb12d8ad5acc84894d3`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `d76eb1d939a5aa21d7a00470ed40f3eaf39bbce30c8d4ec3a37d4d8d6e533a6e`.


The independent review checked the explicit byte lanes against the pinned shifts. The success equation fixes every stored byte and preserves the destination suffix. The short-input proof fixes bounds failure before any write. The independently shifted oracle compares the complete backing view and its guards.

The pinned Go 1.27.0 darwin/arm64 comparison passed 65,715 boundary cases and 60,000 seeded cases. All 24 geometry controls per method passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianPut.lean) · [Comparison](../../../../difftest/encoding/binary/endian-put/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-put/review/main.go)

Previous evidence digest `edd53525156b45cb4507dc33addabf45e51161769513fbdcd0a90a2ca301d56f`.

## Previous HOLLOW verdict

The short-view and successful-suffix equations hold if the successful prefix is written in the opposite endian order. They establish the bounds failure and suffix behavior but do not determine the first bytes of a successful write. The word 1 separates the orders because its nonzero byte belongs at index 7 of the 8-byte encoding. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 65,715 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checks the full backing region and panic class. All 24 independent geometry fixtures passed per method, including short views with unused capacity. [Model](../../../../lean/GoLean/Encoding/Binary/EndianPut.lean) · [Comparison](../../../../difftest/encoding/binary/endian-put/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-put/review/main.go)

Previous reviewed evidence digest `66f4815c655b9d5f78c782e95a5e370cefee777cfb104fbcc0ae96483bc5fa32`.

Previous evidence digest `426a20d9b6f4e0a79a45cc8bfc5f1cfb6da79afc92e609bed2d7ad551aed825d`.
