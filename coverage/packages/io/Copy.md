# Independent review of `io.Copy`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,464 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by preferring ReaderFrom over WriterTo.

The pinned Go 1.27.0 entry point uses WriterTo first, ReaderFrom second and the ordinary buffered copy otherwise. The three public model laws cover every interface flag pair over the registered dispatch scope. The model abstracts the selected callback and the default scratch size. The native control independently checks forwarded callback results and reads the actual ordinary scratch size.

The exact comparison passed 50,464 cases on darwin/arm64, including fixed boundaries and PCG seeds (17, 0), (103, 0) and (2027, 0). The independent five-row dispatch control passed. Reversing the model's callback precedence failed `copy_writerTo`. Running the altered implementation without its rejected proofs also made control row 1 report ReaderFrom in place of WriterTo.

[Model](../../../lean/GoLean/IO/Copy.lean) · [Comparison](../../../difftest/io/copy-dispatch/check.go) · [Independent control](../../../difftest/io/copy-dispatch/review/main.go)

Evidence SHA-256: `4cac03b68c2328d8aee21b868664608fa9555e5bd8875503f0782f859be06092`
