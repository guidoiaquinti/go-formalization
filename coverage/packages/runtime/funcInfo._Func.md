# Independent review of `runtime.funcInfo._Func`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source casts the stored function pointer to `*Func` through `unsafe.Pointer`. It preserves nilness and address, independently of module presence. The theorem quantifies over both module states and every opaque address option. The native fixture compares genuine linked function addresses and nil without using the returned descriptor. [Model](../../../lean/GoLean/Runtime/FunctionInfoCast.lean) · [Comparison](../../../difftest/runtime/function-info-cast/check.go)

All eight pinned Go and interpreted Lean cases and six independent model controls passed. Requiring a module, manufacturing a nonnil result from nil, and reducing the identity modulo 2³² each failed the registered theorem. With the proof omitted for negative control, those mutations failed reviewer rows 3, 1 and 5 respectively. [Reviewer control](../../../difftest/runtime/function-info-cast/review/main.go)

Evidence SHA-256: `9a1d90386fce8073d4b43c550d5ca4bbac8c270fab2b7d4699b841f85dc1d7b4`
