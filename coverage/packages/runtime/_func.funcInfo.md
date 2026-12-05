# Independent review of `runtime._func.funcInfo`

**Verdict: FAITHFUL**

The pinned method retains the function descriptor pointer, skips empty PC/line tables, and pairs the pointer with the first linked module whose half-open table window contains its address. The model accepts an ordered snapshot of nonempty windows. Its first-hit and miss theorems characterize the module choice and preserve the original pointer in both branches. Replacing the returned pointer with zero on a miss failed the kernel proof. Native comparison does not cover overlapping modules or concurrent module loading. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L356-L373) · [Lean model](../../../lean/GoLean/Runtime/RawFunctionInfo.lean)

All 10,831 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. They covered all 10,829 linked function entries in the executable's single PC/line window and two miss cases. The five independent controls use two different linked descriptors, two detached static descriptors, and nil. All passed. Assigning the first module to every receiver failed three, dropping the pointer on a miss failed two, and always returning a nil module or using text ranges instead of metadata ranges each failed two. No controls mutate linked metadata or dereference a numeric address. [Comparison](../../../difftest/runtime/raw-function-info/check.go) · [Runnable control](../../../difftest/runtime/raw-function-info/control/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=_func.funcInfo
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/raw-function-info/control
```

Evidence SHA-256: `0396b2548f68f4ac3d67abf3698392f6c974619f6d2ab63c5a6b7eaa69e7cdbf`
