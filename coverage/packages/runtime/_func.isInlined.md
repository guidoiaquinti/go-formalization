# Independent review of `runtime._func.isInlined`

**Verdict: FAITHFUL**

The pinned method compares the unsigned 32-bit `entryOff` field with the all-ones sentinel. The model uses a 32-bit word, and the theorem characterizes the predicate for every word as equality to (2^{32}-1). The declaration's other fields, object placement, and nil receiver behavior are outside the registered claim. Replacing the Lean sentinel with its predecessor left a kernel goal equating the two different values. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L887-L889) · [Lean model](../../../lean/GoLean/Runtime/FunctionInlined.lean)

All 60,069 Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The comparison uses 69 boundary and single-bit inputs and 20,000 words from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent control uses seven literal outcomes and varies the neighboring name offset independently on a test-only unregistered static descriptor. There were zero mismatches on pinned Go. A sign-bit predicate and a low-16-bit comparison each failed two witnesses. Using the sentinel's predecessor or reading the neighboring name offset instead each failed three. [Comparison](../../../difftest/runtime/function-inlined/check.go) · [Runnable control](../../../difftest/runtime/function-inlined/control/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=_func.isInlined
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/function-inlined/control
```

Evidence SHA-256: `fca42a43768e78bd14c33e1dba5738b20e0fe06e0953bbd595831415f6a28704`
