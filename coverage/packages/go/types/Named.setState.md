# Independent review of `go/types.Named.setState`

**Verdict: FAITHFUL**

The pinned method atomically ORs the mask into its 32-bit state. The model fixes every output bit independently and proves that a zero mask preserves the word. The pinned production build uses `debug = false`. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/named.go#L298-L317) · [Lean model](../../../../lean/GoLean/Go/Types/NamedSetState.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 53,051 profiles. The corpus exhausts combinations of declared subsets and single bits, includes three updates on genuine constructor and underlying-type states, and adds 17,000 inputs per PCG seed pair (17,0), (103,0), and (2027,0). Six independent controls hold the mutex as required and check zero, overlapping, and disjoint masks, including the highest bit. Kernel checking rejects replacing OR with assignment or XOR. The claim covers one update and leaves concurrency, nil receivers, and debug assertions outside scope. [Comparison](../../../../difftest/go/types/named-set-state/check.go) · [Reviewer control](../../../../difftest/go/types/named-set-state/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Named.setState
```

Evidence SHA-256: `ce67b9ec4be1541760fe59749f774c46fba23dc6f5c9615fd98959aa455c876f`
