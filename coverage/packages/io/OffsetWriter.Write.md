# Independent review of `io.OffsetWriter.Write`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,475 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by skipping the cursor advance when the callback also returns an error.

The pinned method delegates at the current cursor and returns the delegated count and error. The cursor advances by that count even on failure. The registered equation specifies the exact request offset, both returned results, and the wrapped update for an arbitrary modeled callback. The shared wrapping helper is independently proved equal to Lean's signed Int64 conversion. Native controls check the exact payload and error identity and observe the cursor through a second delegated write. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L582-L586)

The exact comparison passed 50,475 profiles on Go 1.27.0 darwin/arm64, including 75 deterministic boundaries and 16,800 per PCG seed pair (17, 0), (103, 0) and (2027, 0). The independent paired control passed. Omitting wrapping at the Write update failed `offsetWriterWrite_advances`, and making the wrapping helper an identity failed its independent bridge. With the rejected Write proof removed, the no-wrap mutation advanced from 9223372036854775807 to 9223372036854775808 after a one-byte error result. Go and the original Lean implementation advance to -9223372036854775808.

[Model](../../../lean/GoLean/IO/NewOffsetWriter.lean) · [Comparison](../../../difftest/io/offset-writer-write/check.go) · [Independent control](../../../difftest/io/offset-writer-write/review/main.go)

Evidence SHA-256: `1524f904b8069a30f3e041565ca8a535f1fc53693008df9c7e02ed8288afa973`
