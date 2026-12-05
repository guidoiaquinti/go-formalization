# Independent review of `io.ReadAll`

**Verdict: FAITHFUL**

The repaired theorem characterizes every finite script by independently splitting at the first failure, concatenating the successful chunks in order, and appending the terminating chunk. It specifies EOF suppression, propagation of other errors, and exhaustion. The native comparison observes stop behavior and buffer allocation boundaries, and the independent control checks both EOF and a distinct error after positive and zero-progress successful reads. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L709-L750)

The initial review was HOLLOW because discarding each successful nonterminal read preserved every theorem. On runner row `0 2 0 0 255 0 0 1 1 85 1 0 11`, the mutation produced `0 85` instead of `0 0 255 85`. The repaired script theorem rejects that mutation as well as reversing the order of successful bytes. The proofs also reject including bytes from calls after the first error.

The exact comparison passed 50,416 profiles on Go 1.27.0 darwin/arm64, including 16 deterministic boundaries and 16,800 per PCG seed pair (17, 0), (103, 0) and (2027, 0). The independent Go and two Lean rows passed on the repaired evidence.

[Model](../../../lean/GoLean/IO/ReadAll.lean) · [Comparison](../../../difftest/io/read-all/check.go) · [Independent control](../../../difftest/io/read-all/review/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 50,416 read scripts. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/ReadAll.lean) · [Comparison](../../../difftest/io/read-all/check.go)

Evidence SHA-256: `45628987c12f0e0f204a070d3e12250352c122dc82cf4c056c4dce0065ebf0d2`
