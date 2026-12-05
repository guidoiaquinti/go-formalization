# Independent review of `io.OffsetWriter.Seek`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,600 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by using the base for a current-relative seek.

The pinned [Go method](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L597-L612) selects the base for SeekStart and the cursor for SeekCurrent, rejects other origins, and leaves the cursor unchanged on an error. The public `offsetWriterSeek_int64` theorem specifies every origin, the below-base check, the absolute cursor, and the reported relative offset. Both signed conversions use Lean's `Int64.ofInt` and `toInt` independently of the model's private wrapping helper. The model's error result omits a new cursor, and the independent Go control checks the preserved cursor after each rejection.

The exact comparison passed 50,600 profiles on Go 1.27.0 darwin/arm64, with PCG seed pairs (17, 0), (103, 0) and (2027, 0). All six independent rows passed. The proofs also reject removing wrapping only from the successful relative result.

The initial review was HOLLOW because selecting the current cursor for SeekStart preserved the then-registered proofs. With base 7, cursor 12 and displacement 3, that mutation returned position 8 and cursor 15. Go returned position 3 and cursor 10. The revised SeekStart theorem rejects this mutation.

The next review remained HOLLOW because replacing the shared private wrapping helper with the identity preserved every theorem. With base and cursor both equal to the largest signed 64-bit integer and a SeekStart displacement of 1, Go rejected the wrapped result and left the cursor intact. The altered model instead returned success, relative position 1, and an absolute cursor of 9223372036854775808. The bridge to the independent Int64 conversion now rejects the same mutation.

[Model](../../../lean/GoLean/IO/NewOffsetWriter.lean) · [Comparison](../../../difftest/io/offset-writer-seek/check.go) · [Independent control](../../../difftest/io/offset-writer-seek/review/main.go)

Evidence SHA-256: `e65f7297af2fc1f28ef1ca768cb36824799370b43076bbacbe30e3f967036167`
