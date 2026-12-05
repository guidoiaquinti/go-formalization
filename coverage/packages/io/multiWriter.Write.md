# Independent review of `io.multiWriter.Write`

**Verdict: FAITHFUL**

The repaired prefix theorem fixes which delegates are visited, their byte method and raw payload, and the count and error selected by the first unsuccessful outcome or by exhaustion. The registered result theorem projects that characterization. The updated differential also compares the modeled method and payload trace with the native trace. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/multi.go#L83)

The initial review was HOLLOW because returning after the first complete write preserved all then-registered proofs. The existing independent control uses a three-byte complete write followed by a two-byte write with a named error and verifies that the final delegate is never reached. The original mutation returned `3 0` instead of `2 1`. Reapplying that mutation now fails the prefix bridge.

On Go 1.27.0 darwin/arm64 and Lean 4.35.0, all 585 enumerated scripts and the unchanged reviewer control passed.

[Model](../../../lean/GoLean/IO/MultiWriter.lean) · [Comparison](../../../difftest/io/multi-writer/check.go) · [Independent control](../../../difftest/io/multi-writer/review-methods/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 585 write cases per method. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/MultiWriter.lean) · [Comparison](../../../difftest/io/multi-writer/check.go)

Evidence SHA-256: `3305d1204059792cf841c0400d97dffe2381748622117136998543a27f609fd4`
