# Independent review of `go/token.Token.IsOperator`

**Verdict: FAITHFUL**

The pinned predicate accepts operators and delimiters between the sentinels and separately accepts TILDE. The Lean theorem fixes both the interval and the exceptional token. Replacing TILDE with its successor failed the kernel proof. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/go/token/token.go#L307-L309) · [Lean model](../../../../lean/GoLean/Go/Token/TokenIsKeyword.lean)

All 125,540 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The shared corpus exhausts signed 16-bit values, adds four native signed word edges, and uses 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The shared reviewer control passed 21 literal classification cases. Omitting TILDE failed one case. Witnesses include token delimiters, a compound operator and both neighbors of TILDE. [Comparison](../../../../difftest/go/token/token-is-keyword/check.go) · [Runnable control](../../../../difftest/go/token/token-is-keyword/review/main.go)

```sh
make diff TARGET=go/token PACKAGE=go/token SYMBOL=Token.IsOperator
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current exact replay passed 125,540 profiles and all 21 shared classification controls. Omitting the TILDE case failed the biconditional and is detected independently in the native witness set.

Evidence SHA-256: `3a20fd0291888d423a8d1a8b5892353dfc0dc62c0ae66953e9a569b5d2b88325`
