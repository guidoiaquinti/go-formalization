# Independent review of `go/types.nodeQueue.Pop`

**Verdict: FAITHFUL**

The pinned method removes the last live element, resets the returned node's cached index, then shortens the receiver slice without replacing the underlying array or modifying another node. The theorem characterizes the returned identity, live length, capacity, every backing slot and all cached indices for a nonempty queue. A shared node identity observes the same index reset through any remaining alias. A nil or empty receiver, nil live nodes, heap reordering and concurrent mutation are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/initorder.go#L342-L348) · [Lean model](../../../../lean/GoLean/Go/Types/NodeQueuePop.lean)

On pinned Darwin/arm64 the exact 726 deterministic traces passed in Go and Lean. The independent trace starts from a subslice with a prefix sentinel, two spare slots and a second slice header. It checks all pointers and dependency counts and checks that popping a node resets the same pointer still reachable earlier in the live queue. The Lean control compares the matching three-step observation with fixed expected output. [Comparison](../../../../difftest/go/types/node-queue-pop/check.go) · [Reviewer control](../../../../difftest/go/types/node-queue-pop/review/main.go)

Scratch mutations that skipped the index reset, cleared the removed backing slot, or shrank the receiver capacity all left their respective preservation obligations unproved. [Lean model](../../../../lean/GoLean/Go/Types/NodeQueuePop.lean)

Evidence SHA-256: `b9a434cd1c62fd02ad026eff88084f3eb623d1fbe577d93a92b9ac28c01654b1`
