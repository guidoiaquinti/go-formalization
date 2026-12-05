# Independent review of `runtime.runtime_FrameStartLine`

**Verdict: FAITHFUL**

The pinned helper returns the stored start line of a present frame. The Lean theorem quantifies over both line values and returns the recorded start exactly, regardless of the current line. Returning the current line instead failed the kernel proof. Frame metadata construction and nil pointers remain outside scope. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L211-L216) · [Lean model](../../../lean/GoLean/Runtime/FrameStartLine.lean)

All 60,026 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64, including one genuine frame, 25 boundary cases, and 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. All seven independent controls passed. Two genuine frames use separate current lines in the same function and share its independently captured declaration line. Synthetic controls include negative, zero, equal, and wide line values. Returning the current line failed six witnesses. Clamping negatives, replacing zero with the current line, and truncating to a signed 32-bit value each failed one. [Comparison](../../../difftest/runtime/frame-start-line/check.go) · [Runnable control](../../../difftest/runtime/frame-start-line/control/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=runtime_FrameStartLine
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/frame-start-line/control
```

Evidence SHA-256: `0a6e7c425c7983e64a2dec74d383d9ae678f0e4d3ea5a4ad0c8dc3d75a8022cd`
