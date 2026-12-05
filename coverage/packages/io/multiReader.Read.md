# Independent review of `io.multiReader.Read`

**Verdict: FAITHFUL**

The repaired prefix theorem selects every initial empty EOF and then the first other modeled reply. It characterizes call history, the exact remaining suffix, preservation of a non-EOF active reader, and EOF suppression when a positive EOF reply leaves another reader. The registered result theorem projects the count, error and remaining length. The updated differential compares call count and suffix in the modeled post-flattening scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/multi.go#L17)

The initial review was HOLLOW because returning EOF on a positive EOF reply even when another reader remained preserved all then-registered proofs. The existing independent control observes suppression after the first delegate and verifies that the next read reaches the second delegate. The original mutant returned `1 1 1` instead of `1 0 1`. Reapplying it now fails the prefix bridge.

On Go 1.27.0 darwin/arm64 and Lean 4.35.0, all 259 enumerated scripts passed, with flat and singleton-nested native cases, along with the unchanged reviewer control.

[Model](../../../lean/GoLean/IO/MultiReader.lean) · [Comparison](../../../difftest/io/multi-reader/check.go) · [Independent control](../../../difftest/io/multi-reader/review-read/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 259 read scripts in flat and singleton-nested forms. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/MultiReader.lean) · [Comparison](../../../difftest/io/multi-reader/check.go)

Evidence SHA-256: `38586dc6d509f45d2910ac74173e4b95693abc60d45eb669f711510ab5214908`
