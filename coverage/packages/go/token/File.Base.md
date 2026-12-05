# Independent review of `go/token.File.Base`

**Verdict: FAITHFUL**

The pinned method returns the stored base position. The Lean theorem fixes the exact projection for arbitrary signed fields, and a separate theorem fixes the nil-receiver outcome. Reading size instead of base failed the projection theorem. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/go/token/position.go#L126-L128) · [Lean model](../../../../lean/GoLean/Go/Token/FileBase.lean)

All 60,024 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The shared corpus includes 24 nil, zero, boundary and automatic registration profiles and 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent Go control checked explicit and automatic bases, a base near the native integer limit, a zero-value file, and access after removing a file from its set. Using size as the base failed five observations. Truncating the base to signed 32 bits failed one on this 64-bit target. All six native observations passed, and the nil receiver produced the expected runtime panic. A nil-tolerant substitution was rejected. The scope covers the accessor, with registration validation and position translation outside the claim. [Comparison](../../../../difftest/go/token/file-base/check.go) · [Runnable control](../../../../difftest/go/token/file-base/control/main.go)

```sh
make diff TARGET=go/token PACKAGE=go/token SYMBOL=File.Base
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/token/file-base/control
```

On 2026-12-03, the exact selector replayed the current shared File metadata comparison and registered control on Go 1.27.0 and Lean 4.35.0, Darwin arm64. All 60,024 profiles and six independent metadata observations passed. The control again rejected size substitution on five observations and signed 32-bit truncation on one. Replacing the Lean base projection with size failed `fileBase_stored`. Returning zero for a nil receiver failed `fileBase_nil`. The current evidence supports the archived verdict for this accessor.

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current exact replay passed all 60,024 profiles and the six independent metadata observations. The control rejected the size substitution on five observations and signed 32-bit truncation on one. Replacing the Lean base projection with size failed the stored-base theorem.

Evidence SHA-256: `a697197611cdfe0bed5d29d9ff3e39cafe4a07934b57bebe86ce1d144cf474ee`
