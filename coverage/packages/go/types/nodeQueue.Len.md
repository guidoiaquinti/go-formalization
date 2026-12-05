# Independent review of `go/types.nodeQueue.Len`

**Verdict: FAITHFUL**

The pinned value receiver calls the built-in slice length operation. The model projects the two observable header counts, and its exactness theorem fixes the live count for every header. The additional equation relates adjacent live counts at the same capacity. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/initorder.go#L313-L315) · [Lean model](../../../../lean/GoLean/Go/Types/NodeQueueLen.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 16,836 deterministic profiles. The corpus exhausts lengths for capacities 0–128, includes slices at both ends of a backing array, and compares a shortened queue and a retained alias. Five independent controls exercise nil, interior full slice expressions, a nonzero-capacity empty slice, and a queue containing nil nodes. Two controls have the same live slots and different capacities. A mutation that returns capacity fails the kernel's exactness and adjacent-length equations. Queue ordering and heap effects are outside the claim. [Comparison](../../../../difftest/go/types/node-queue-len/check.go) · [Independent control](../../../../difftest/go/types/node-queue-len/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=nodeQueue.Len
```

Evidence SHA-256: `fae3b55d067cdc275052f67ba08c80ccf587d5563d322e5f6bd464286740773e`
