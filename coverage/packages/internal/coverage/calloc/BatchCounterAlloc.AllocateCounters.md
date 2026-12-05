# Independent review of `internal/coverage/calloc.BatchCounterAlloc.AllocateCounters`

**Verdict: FAITHFUL**

Evidence SHA-256: `bfcd0a3e255b11d227b5c97d7e00164f7f7c59aa3a586dca4cd9eab036c03f27`

Pinned Go returns a prefix of the pool and retains its suffix. An insufficient pool is replaced by at least 8192 zeroed counters. The Lean proofs cover length, capacity, reuse and negative requests for reachable pools whose length equals capacity. Native checks exercise actual backing identity and fresh zeroing.

The comparison passed 51,072 profiles on Go 1.27.0, Darwin arm64, including 72 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The reviewer control checked partial and exact fits followed by growth, and rejected clamping the returned capacity. Nil receivers, allocation failure and concurrent calls remain outside scope.

[Model](../../../../../lean/GoLean/Internal/Coverage/CounterAlloc.lean) · [Comparison](../../../../../difftest/internal/coverage/calloc/allocate/check.go) · [Control](../../../../../difftest/internal/coverage/calloc/allocate/review/main.go)
