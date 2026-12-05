# Independent review of `go/token.Token.IsLiteral`

**Verdict: FAITHFUL**

The pinned predicate accepts IDENT and the five literal classes between its sentinels. The Lean theorem fixes the exact interval for any signed input. Including the lower sentinel failed the kernel proof. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/go/token/token.go#L303) · [Lean model](../../../../lean/GoLean/Go/Token/TokenIsKeyword.lean)

All 125,540 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The shared corpus exhausts signed 16-bit values, adds four native signed word edges, and uses 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The shared reviewer control passed 21 literal classification cases. Excluding IDENT failed one case. The witnesses include both actual endpoint tokens, a floating-point literal, neighbors outside the literal interval, and native signed extrema. [Comparison](../../../../difftest/go/token/token-is-keyword/check.go) · [Runnable control](../../../../difftest/go/token/token-is-keyword/review/main.go)

```sh
make diff TARGET=go/token PACKAGE=go/token SYMBOL=Token.IsLiteral
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current exact replay passed 125,540 profiles and all 21 shared classification controls. Accepting the lower sentinel failed the exact interval theorem. The native control distinguishes IDENT from the neighboring nonliteral tokens.

Evidence SHA-256: `d614d466d0d8bdd6e8a2bf7fedd7f7a561a716380fdc50a92ecfb9179522444e`
