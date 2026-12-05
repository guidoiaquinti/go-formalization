# Independent review of `iter.newcoro`

**Verdict: FAITHFUL**

The pinned declaration invokes the runtime constructor, which creates the coroutine participant in a waiting state before returning the handle. The registered theorem establishes that the caller is running and the worker is waiting immediately after creation. This proves the claimed initial state in the two-participant projection. Exact handle identity is exercised by the Go fixture. The review excludes runtime scheduling internals, thread locks, fatal misuse, panics, and Goexit. [Model](../../../lean/GoLean/Iter/Coro.lean)

The Go and Lean comparison passed 51,008 serial coroutine traces on Go 1.27.0, darwin/arm64. The native fixture checks that the callback has yet to run when creation returns, and that it receives the returned handle once the caller switches. The traces include eight fixed lengths from zero through seven yields and 17,000 samples per seed 17, 103, and 2027. [Comparison](../../../difftest/iter/coro/check.go)

The independent control calls the pinned constructor with a callback that increments a counter and records its handle. Creation leaves the count at zero, and switching once runs the callback with the returned handle. The control then wraps creation with an eager first switch. The assertion fails with `callback ran before first switch: calls=1`. Both control paths use a callback that returns normally. [Reviewer control](controls/Newcoro/main.go)

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/iter/coro/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/iter/controls/Newcoro/main.go
```

An independent replay rechecked the pinned initial blocked goroutine against the registered theorem and passed all 51,008 coroutine traces and the eager-start reviewer control after integration of the strengthened iterator proofs.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `d7ae898e9d5484dadab5c8291b41c5de9a88f7f0b1d46f1dbf77826e04c6e064`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=iter`. The verdict applies to the recorded scope.
