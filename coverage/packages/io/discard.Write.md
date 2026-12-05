# Independent review of `io.discard.Write`

**Verdict: FAITHFUL**

The pinned [Go 1.27.0 method](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L647-L649) reads the slice length and returns it with nil error. The theorem covers both outputs for arbitrary lists. Native controls invoke the concrete discard implementation through the pinned global's Writer interface and assert that every byte in the original backing array, including guards outside the passed slice, remains unchanged on both nonempty and empty writes.

The exact comparison passed 50,404 cases on darwin/arm64, with PCG seed pairs (17, 0), (103, 0) and (2027, 0). Both reviewer rows passed. Adding one to the model's count failed `discardWrite_result`. The altered implementation without the rejected proof returned five instead of four on the subslice row and one instead of zero on the empty row.

[Model](../../../lean/GoLean/IO/Discard.lean) · [Comparison](../../../difftest/io/discard-write/check.go) · [Independent control](../../../difftest/io/discard-write/review/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 50,404 slice cases. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/Discard.lean) · [Comparison](../../../difftest/io/discard-write/check.go)

Evidence SHA-256: `12ac0f110f26b4a7daaa3f23ae0eecb177cc945a7e6e2f0e87652eb4248a873d`
