# Independent review of `runtime.StackRecord.Stack`

**Verdict: FAITHFUL**

Evidence SHA-256: `bad605057d00112f417883ebeb9d12c6f7267766189b9332db15fe9420ba245c`

The pinned method scans 32 slots in order and slices the original array at the first zero. When there is no zero, it returns the entire slice. The Lean model takes the prefix of nonzero slots. Its two theorems establish the result for a prefix followed by zero and for an entirely nonzero list. The Go comparison constructs both cases, tests every possible stopping position, and separately checks capacity and backing-array identity. The Lean claim covers the returned sequence. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/runtime/mprof.go#L840-L854) · [Lean model](../../../lean/GoLean/Runtime/StackRecord.lean) · [Comparison](../../../difftest/runtime/stack-record/check.go)

The scoped comparison passed 60,100 records with Go 1.27.0 and Lean 4.35.0 on Darwin arm64. It included one stack captured by runtime.Callers and 20,000 generated records per PCG pair (17, 0), (103, 0), and (2027, 0). The independent control checks 33 stopping positions, including a full record. Go matched all 33. A mutant that returns all slots failed 32 cases, and a mutant that stops at the last zero failed 31. [Control](controls/StackPrefixes/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=StackRecord.Stack
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/runtime/controls/StackPrefixes
```
