# Independent review of `io.multiWriter.WriteString`

**Verdict: FAITHFUL**

The repaired prefix theorem independently chooses each delegate’s string or byte method, passes the original raw payload, and retains the exact visited prefix through the first unsuccessful outcome. The registered result theorem projects that characterization. The updated differential compares both method and byte traces, including invalid UTF-8. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/multi.go#L99)

The initial review was HOLLOW because forcing the byte route on lists of at least two writers preserved all then-registered proofs. The existing independent control exercises a byte writer followed by a string writer whose fallback must remain unused. The mutant returned `0 3` instead of `3 0`. Reapplying it now fails the prefix bridge.

On Go 1.27.0 darwin/arm64 and Lean 4.35.0, all 585 enumerated scripts and the unchanged reviewer control passed.

[Model](../../../lean/GoLean/IO/MultiWriter.lean) · [Comparison](../../../difftest/io/multi-writer/check.go) · [Independent control](../../../difftest/io/multi-writer/review-methods/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 585 write cases per method. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/MultiWriter.lean) · [Comparison](../../../difftest/io/multi-writer/check.go)

Evidence SHA-256: `29a23d9eaee4fb4235f73c8f1039366bb77db0034a03f7253a99d606798256a5`
