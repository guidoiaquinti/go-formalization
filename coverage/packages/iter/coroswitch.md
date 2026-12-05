# Independent review of `iter.coroswitch`

**Verdict: FAITHFUL**

The pinned declaration invokes the runtime coroutine switch. The runtime parks the running participant and resumes the blocked participant. Normal callback return invokes the runtime's coroutine exit, which closes the coroutine and resumes the caller. The single-handoff theorem fixes both the active and blocked participants after one switch. The worker-return theorem fixes the caller as active and the waiting side as absent. The two-switch identity is a consequence of exchanging the roles twice. The absent-waiter result represents closure in Lean. The check makes only valid serial calls and does not attempt another native switch after closure. Runtime scheduler internals, thread locks, fatal misuse, panics, and Goexit are outside scope. [Model](../../../lean/GoLean/Iter/Coro.lean)

Go and Lean agreed on 51,008 traces on Go 1.27.0, darwin/arm64. The fixed cases cover zero through seven yields, with 17,000 additional traces per seed 17, 103, and 2027. The independent control checks worker entry, the caller's resumption, and the worker's subsequent return. A no-op first-switch wrapper fails with an empty trace where worker entry is required. [Comparison](../../../difftest/iter/coro/check.go) · [Reviewer control](controls/Handoff/main.go)

```sh
make diff TARGET=iter PACKAGE=iter SYMBOL=coroswitch
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/iter/controls/Handoff/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `f911954450db8919f137fd3fa2847f0640abd235a6b23569eb7cc161431cf35e`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=iter`. The verdict applies to the recorded scope.
