# Independent review of `go/token.File.Size`

**Verdict: FAITHFUL**

The pinned method returns the stored byte size. The Lean theorem fixes the exact projection for arbitrary signed fields, and a separate theorem fixes the nil-receiver outcome. Reading base instead of size failed the projection theorem. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/go/token/position.go#L131-L133) · [Lean model](../../../../lean/GoLean/Go/Token/FileBase.lean)

All 60,024 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The shared corpus includes 24 nil, zero, boundary and automatic registration profiles and 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent Go control checked the byte size of empty, zero-value and registered files with edited line tables, and a file after removal from its set. Returning the line count failed five observations. All six native observations passed, and the nil receiver produced the expected runtime panic. A nil-tolerant substitution was rejected. The scope covers the accessor, with registration validation and position translation outside the claim. [Comparison](../../../../difftest/go/token/file-base/check.go) · [Runnable control](../../../../difftest/go/token/file-base/control/main.go)

```sh
make diff TARGET=go/token PACKAGE=go/token SYMBOL=File.Size
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/token/file-base/control
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current exact replay passed all 60,024 profiles and the six independent metadata observations. The control rejected replacing the byte size with the line count on five observations. Replacing the Lean size projection with base failed the stored-size theorem.

Evidence SHA-256: `fd5174b4ac9198e18c0a865a403d9257a67d689609fe8c4027643b432b2a4950`
