# Independent review of `io.NewOffsetWriter`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,415 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by initializing the current offset to zero.

The pinned [Go constructor](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L578-L580) returns a fresh wrapper whose writer is the supplied interface and whose base and current offset both equal the argument. The registered theorem establishes all three represented fields. The independent Go control checked fresh identity, the absence of constructor I/O, and the original writer and offsets through one follow-up write and positional write at each of two bases. Identity and I/O checks are native-only, as declared in the record.

The exact comparison passed 50,415 profiles on Go 1.27.0 darwin/arm64, with PCG seed pairs (17, 0), (103, 0) and (2027, 0). Both independent rows passed. Initializing the cursor to zero failed the field theorem. Without that rejected proof, the altered model returned `7 -19 0` for the first row, where the expected result was `7 -19 -19`.

[Model](../../../lean/GoLean/IO/NewOffsetWriter.lean) · [Comparison](../../../difftest/io/new-offset-writer/check.go) · [Independent control](../../../difftest/io/new-offset-writer/review/main.go)

Evidence SHA-256: `fdb9105397c769bde863587d91939dfb94e4cde7a1b9a1453f3d2df61ff4a697`
