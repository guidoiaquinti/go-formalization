# Independent review of `go/token.Token.IsKeyword`

**Verdict: FAITHFUL**

The pinned predicate excludes the two sentinels and accepts the 25 tokens between them. The Lean theorem pins the exact interval on arbitrary signed input. Including the upper sentinel failed the kernel proof. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/go/token/token.go#L313) · [Lean model](../../../../lean/GoLean/Go/Token/TokenIsKeyword.lean)

All 125,540 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The shared corpus exhausts signed 16-bit values, adds four native signed word edges, and uses 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The shared reviewer control passed 21 literal classification cases. Accepting the lower sentinel failed one case. The controls include the two ends of the interval, an interior keyword, and native signed extrema. [Comparison](../../../../difftest/go/token/token-is-keyword/check.go) · [Runnable control](../../../../difftest/go/token/token-is-keyword/review/main.go)

```sh
make diff TARGET=go/token PACKAGE=go/token SYMBOL=Token.IsKeyword
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current exact replay passed 125,540 profiles and all 21 shared classification controls. Including the upper sentinel failed the exact interval theorem, and the native witnesses distinguish endpoint keywords from the sentinels.

Evidence SHA-256: `9ce5eb0d9f3ed5a9c8bd16f4d6e3572f70ea020ceee832372d06536b7df30cc0`
