# Independent review of `go/types.nodeQueue.Push`

**Verdict: FAITHFUL**

The pinned body immediately panics with the string `unreachable` without inspecting its receiver or argument. The theorem quantifies over both input types and fixes the panic message and preserved state. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/initorder.go#L338-L340) · [Lean model](../../../../lean/GoLean/Go/Types/NodeQueuePush.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 42 deterministic cases spanning six receiver shapes and seven argument choices. Three independent controls cover a nil receiver, an offset subslice with a spare slot and retained backing view, and a function argument whose body would fail if called. The Go controls check both the live slice and shared nodes, including the argument node. Kernel checking rejects returning normally or substituting a different panic string. Argument evaluation and propagation beyond immediate recovery are outside the claim. [Comparison](../../../../difftest/go/types/node-queue-push/check.go) · [Reviewer control](../../../../difftest/go/types/node-queue-push/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=nodeQueue.Push
```

Evidence SHA-256: `0346435fd9dd128311a9e315d807d9f08667360fa78b7bc4abd6181857327460`
