# Independent review of `runtime.runtime_FrameSymbolName`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source returns `Frame.Function` when function metadata is invalid. With valid metadata, it returns the source function's raw name as resolved by the inline unwinder. The theorem covers both outcomes for arbitrary projected bytes. Native fixtures verify genuine ordinary and generic symbols, including independent display text. Unwinding and inline-frame reconstruction remain outside scope. [Model](../../../lean/GoLean/Runtime/FrameSymbolName.lean) · [Comparison](../../../difftest/runtime/frame-symbol-name/check.go)

All 60,010 pinned Go and interpreted Lean cases and five independent model controls passed. Returning an empty fallback, removing generic brackets and their contents, and using the fallback for an empty resolved name each failed a registered proof. With proofs omitted for negative control, those mutations failed reviewer rows 1, 2 and 3, respectively. The empty resolved-name control exercises the model projection. [Reviewer control](../../../difftest/runtime/frame-symbol-name/review/main.go)

Evidence SHA-256: `fb099800f13a22fa5c3ca54f046ef071f1d781715d26dd2dcfd72796e0fd97d4`
