# Independent review of `io.discard.ReadFrom`

**Verdict: FAITHFUL**

The repaired `discardReadFrom_schedule` theorem separately identifies the successful prefix, sums its counts, and adds the first failing read's count before filtering its error. The original mutation that drops counts from successful nonterminal reads now fails the schedule proof. The registered comparison and prefix/terminal-count control passed together on the repaired baseline, including 50,404 profiles for the exact method.

The claim remains scoped to finite scripted reads with totals fitting int64. Scratch-pool reuse is outside scope. [Comparison](../../../difftest/io/discard-stream/check.go) · [Reviewer control](../../../difftest/io/discard-stream/review-read-from/main.go)

## Previous HOLLOW verdict

The pinned method adds every returned read count, stops at the first error, and suppresses only EOF. Both registered proofs start at a failing read. They do not constrain accumulation through preceding successful reads. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L662-L676)

Dropping the count of each successful nonterminal read preserved every theorem. On runner row `1 2 0 0 0 3 1 4 0`, the mutation returned `3 0` instead of `5 0`. The independent native control checks a positive success, a zero-progress success and a terminal three-byte result, with both EOF and a distinct error. It checks every request size and fails if the reader is called again after the terminal result.

The exact comparison passed 50,404 profiles on Go 1.27.0 darwin/arm64, including four deterministic boundaries and 16,800 per PCG seed pair (17, 0), (103, 0) and (2027, 0). Both independent native and Lean controls passed on the original evidence.

[Model](../../../lean/GoLean/IO/Discard.lean) · [Comparison](../../../difftest/io/discard-stream/check.go) · [Independent control](../../../difftest/io/discard-stream/review-read-from/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 50,404 cases per discard method. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/Discard.lean) · [Comparison](../../../difftest/io/discard-stream/check.go)

Evidence SHA-256: `5540f6af157c5147f8df7ec2a359dc2b84e7275c9d9f01e1625478b565d86977`
