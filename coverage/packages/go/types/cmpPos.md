# Independent review of `go/types.cmpPos`

**Verdict: FAITHFUL**

The pinned implementation subtracts raw positions at native integer width. The Lean proofs characterize signed wraparound and ordinary subtraction for nonnegative representable positions. The scoped comparison passed 60,100 profiles on Go 1.27.0 and Lean 4.35.0 using PCG seeds (17, 0), (103, 0), and (2027, 0). [Model](../../../../lean/GoLean/Go/Types/CmpPos.lean) · [Comparison](../../../../difftest/go/types/cmp-pos/check.go)

Six independent controls check signed differences, equality, both wraparound directions, and cross-file registration order. A sign-only comparison disagrees on five cases. The cross-file control registers z.go before a.go and observes a positive difference for a.go minus z.go. This verifies numeric order and documents the private comment discrepancy. [Runnable control](../../../../difftest/go/types/cmp-pos/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=cmpPos
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/cmp-pos/review
```

Evidence SHA-256: `e59ab547a20322e7f161ff6461161671a9aab0e025125ab07c3835cec85812a7`
