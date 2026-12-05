# Independent review of `go/types.nodeQueue.Swap`

**Verdict: FAITHFUL**

The pinned method reads both node pointers before exchanging the selected slots, then writes the cached index of the first node followed by the cached index of the second. The pointwise theorems characterize every slot and every node index, including the final index of an aliased node and a refreshed index on self-swap. They also preserve indices for nodes outside the selected pair. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/initorder.go#L317-L321) · [Lean model](../../../../lean/GoLean/Go/Types/NodeQueueSwap.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 7,653 deterministic profiles. The corpus exhausts ordered slot pairs through queue length five over three distinct node identities. Four independent controls cover distinct identities observed through a second slice view, both orders for swapping two references to one node, and self-swap. Reversing the index writes failed the index theorem. Invalid indices, nil node pointers, and other heap methods are outside the claim. [Comparison](../../../../difftest/go/types/node-queue-swap/check.go) · [Reviewer control](../../../../difftest/go/types/node-queue-swap/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=nodeQueue.Swap
```

Evidence SHA-256: `32bcee4bbc85b66444c92c426f723101900323b4ffe7f8eeb9705bdc223b9082`
