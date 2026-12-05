# Independent review of `go/types.nodeQueue.Less`

**Verdict: FAITHFUL**

The pinned comparison first gives constants priority, then compares incoming dependency counts, then compares source order when both earlier keys tie. The final comparison is strict and does not use pointer identity or object name to break ties. The `priority` theorem specifies the exact lexicographic condition over both arbitrary projected nodes, and `same_node` gives irreflexivity. Invalid indices, nil metadata, negative dependency counts and graph construction are outside scope. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/go/types/initorder.go#L323-L336) · [Lean model](../../../../lean/GoLean/Go/Types/NodeQueueLess.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 5,700 deterministic profiles in `make diff TARGET=go/types PACKAGE=go/types SYMBOL=nodeQueue.Less`. The independent in-package control passed 24 ordered comparisons, including priorities that disagree with later keys, max signed dependency counts and high unsigned source orders, distinct constant and nonconstant ties, and same-index checks. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/node-queue-less/review`. [Reviewer control](../../../../difftest/go/types/node-queue-less/review/main.go)

Three separate Lean mutations failed kernel checking. Inverting constant priority, comparing source order before dependencies, and placing equal-key nodes before each other all failed the independent lexicographic proof.

Evidence SHA-256: `68e4b56e3bc8052f531ebf9be967a5e530eff39b2f66045022c1101a54f69174`
