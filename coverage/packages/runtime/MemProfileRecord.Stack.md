# Independent review of `runtime.MemProfileRecord.Stack`

**Verdict: FAITHFUL**

Evidence SHA-256: `2807ada75203eb0f18b5b4a439bbe8996f098995c027203dc537d68fe89a5824`

The pinned method scans the stack slots in order and never reads the allocation counters. It returns the slice before the first zero, or all slots if none is zero. The Lean model projects only the slots and uses the same prefix operation as StackRecord.Stack. The two theorems quantify over all four counters and prove the terminated and full cases. Go tests the returned sequence across varied counters and checks slice capacity and backing-array identity. Profiler sampling is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/runtime/mprof.go#L878-L903) · [Lean model](../../../lean/GoLean/Runtime/MemProfileStack.lean) · [Comparison](../../../difftest/runtime/mem-profile-stack/check.go)

The scoped comparison passed 60,100 records with Go 1.27.0 and Lean 4.35.0 on Darwin arm64. It included every stopping position, a genuine runtime.Callers capture in a memory profile record, and 20,000 records per PCG pair (17, 0), (103, 0), and (2027, 0). The independent control checks 33 stopping positions with nonzero allocation counters. Go matched all 33. Returning all slots failed 32 cases, and stopping at the last zero failed 31. [Control](controls/StackPrefixes/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=MemProfileRecord.Stack
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/runtime/controls/StackPrefixes
```
