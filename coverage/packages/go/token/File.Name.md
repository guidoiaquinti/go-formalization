# Independent review of `go/token.File.Name`

**Verdict: FAITHFUL**

The pinned method returns the stored filename byte for byte. The Lean theorem fixes the complete byte list and the nil-receiver outcome. Replacing the result of a present file with an empty list failed the projection theorem. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/go/token/position.go#L121-L123) · [Lean model](../../../../lean/GoLean/Go/Token/FileBase.lean)

All 60,024 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The shared corpus includes 24 nil, zero, boundary and automatic registration profiles and 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent Go control checked original filename bytes including NUL, Unicode and an invalid byte, and used an adjusted line-table name and a removed file. Taking the basename failed three observations, and reading the adjusted name failed two. All six native observations passed, and the nil receiver produced the expected runtime panic. A nil-tolerant substitution was rejected. The scope covers the accessor, with registration validation and position translation outside the claim. [Comparison](../../../../difftest/go/token/file-base/check.go) · [Runnable control](../../../../difftest/go/token/file-base/control/main.go)

```sh
make diff TARGET=go/token PACKAGE=go/token SYMBOL=File.Name
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/token/file-base/control
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current exact replay passed all 60,024 profiles and the six independent metadata observations. The control rejected basename extraction on three observations and reading the adjusted filename on two. Returning an empty name for every present receiver failed the stored-name theorem.

Evidence SHA-256: `5a861d6454b9958dce1d2d887227ad3382dedefcfbeb578a6d7fe705e609f847`
