# Independent review of `io.CopyN`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,426 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by normalizing a short successful copy to EOF only when it copied zero bytes.

The pinned Go 1.27.0 entry point delegates through a LimitedReader and then normalizes the count and error. The public model laws independently characterize exact-count error suppression, EOF on a short error-free delegated result and preservation of an explicit failure when the count differs. The native control observes the real LimitedReader and byte boundary and checks both ordinary stream behavior and a simultaneous complete count and write failure.

The exact comparison passed 50,426 cases on darwin/arm64, including fixed boundaries and PCG seeds (17, 0), (103, 0) and (2027, 0). The independent four-row control passed. Returning the delegated error on exact count failed `copyN_complete`. Running the altered implementation without its rejected proofs also made control row 1 report `2 write` instead of `2 ok`.

[Model](../../../lean/GoLean/IO/CopyN.lean) · [Comparison](../../../difftest/io/copy-n/check.go) · [Independent control](../../../difftest/io/copy-n/review/main.go)

Evidence SHA-256: `ecfccce539f8d8f144cefcd75298e8dbb466649e2a3f8ea02248fb0b9a6a1f3a`
