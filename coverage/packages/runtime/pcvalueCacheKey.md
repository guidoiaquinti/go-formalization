# Independent review of `runtime.pcvalueCacheKey`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source divides the unsigned PC by the native pointer size and reduces the quotient modulo the two cache entries. The block equation determines the result for every PC with a positive pointer size by quotient and remainder. The second equation bounds the output to the two buckets. Cache behavior and the validity of any address represented by a PC are outside scope. [Model](../../../lean/GoLean/Runtime/PCValueCacheKey.lean) · [Comparison](../../../difftest/runtime/pcvalue-cache-key/check.go)

All 60,320 pinned Go and interpreted Lean cases and six independent model controls passed. Native comparison exercised the 64-bit carrier, and the controls additionally exercised a four-byte pointer size in Lean. Using the PC low bit, hardcoding an eight-byte pointer size, and reducing modulo four each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 1, 5 and 4 respectively. [Reviewer control](../../../difftest/runtime/pcvalue-cache-key/review/main.go)

Evidence SHA-256: `fc95051a000e6eb76d95c3ed2cc469e95b9d60a39bd9cb5b2cc93155bffc5949`
