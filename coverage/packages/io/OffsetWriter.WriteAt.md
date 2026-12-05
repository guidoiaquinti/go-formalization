# Independent review of `io.OffsetWriter.WriteAt`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,475 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by using the live cursor as the base for a positioned write.

The repaired `offsetWriterWriteAt_int64` theorem specifies the entire result for every relative offset and callback, including the wrapped absolute argument, both callback result components, rejection, and the unchanged cursor. The original mutation that delegates at the base now fails that theorem.

The independently registered control adds a moved-cursor fixture. The callback returns a distinct count and error for an incorrect offset, while the result must still preserve the moved cursor. A scratch model that records the correct delegated offset but invokes the callback at the base fails with `9 0 9 10` instead of `9 1 1 10`. The original signed-overflow control, the new callback control, and the scoped comparison passed together. [Reviewer control](../../../difftest/io/offset-writer-write/review-write-at/main.go)

## Previous HOLLOW verdict

The pinned method rejects negative relative offsets, then translates accepted offsets by the initial base with signed int64 wrapping and forwards the delegated result. The registered theorems prove rejection and cursor preservation. They leave the entire accepted-offset callback address, count, and error result unproved. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L588) · [Lean model](../../../lean/GoLean/IO/NewOffsetWriter.lean)

`make diff TARGET=io PACKAGE=io SYMBOL=OffsetWriter.WriteAt` matched 50,475 profiles on Go 1.27.0 and Lean 4.35.0, Darwin/arm64. The 75 signed boundaries and 16,800 per PCG pair (17,0), (103,0), and (2027,0) compare delegation, callback payload, count, error identity, and cursor preservation through a later write. The compiled check passes an offset-independent result callback to Lean, while comparing the model's recorded delegated address directly. [Comparison](../../../difftest/io/offset-writer-write/check.go)

Changing the accepted branch to `let absolute := state.base` compiled the model with both registered theorems. For base MaxInt64 and relative offset 1, Go delegates at MinInt64 while the mutant delegates at MaxInt64. `GOTOOLCHAIN=go1.27.0 go run ./difftest/io/offset-writer-write/review-write-at` passed against the original and rejected the mutation. The fixture verifies the short-write count, exact error identity, payload, and that the subsequent ordinary write still starts at MaxInt64. [Reviewer control](../../../difftest/io/offset-writer-write/review-write-at/main.go)

Evidence SHA-256: `d977994c317c8135053ef81abc20d9f35c018f81e5e8c6d7ba0423f17b8ad7e2`
