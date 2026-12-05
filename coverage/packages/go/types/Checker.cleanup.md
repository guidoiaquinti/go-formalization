# Independent review of `go/types.Checker.cleanup`

**Verdict: FAITHFUL**

The pinned method checks the current queue length on every iteration, runs appended callbacks in order, and clears the cleaner slice on ordinary completion. The registered equations cover the consumed prefix, the order of its appended work, and the nil final queue for finite scripts with a sufficient work budget. The registered scope excludes panicking callbacks and queue replacement. The independent native control checks append order across two generations of work, repeats cleanup, and confirms that a preallocated empty slice becomes nil and the package remains unchanged. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/check.go#L524-L530)

The exact comparison passed 156 deterministic profiles on Go 1.27.0 darwin/arm64. The independent native control and two Lean rows passed. Dropping appended work or putting it at the front both failed `orderedPrefix`. With their rejected proofs removed, the respective mutations produced `nil:0,1` and `nil:0,2,5,3,1,4` instead of `nil:0,1,2,3,4,5`.

[Model](../../../../lean/GoLean/Go/Types/CheckerCleanup.lean) · [Comparison](../../../../difftest/go/types/checker-cleanup/check.go) · [Independent control](../../../../difftest/go/types/checker-cleanup/review/main.go)

Evidence SHA-256: `dacdd139157a8815456eec597b258184a0217424ff9d220334ef0045ae3be5ae`
