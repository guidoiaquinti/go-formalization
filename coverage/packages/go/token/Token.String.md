# Independent review of `go/token.Token.String`

**Verdict: FAITHFUL**

The pinned formatter reads known spellings and uses signed decimal token(n) for missing entries. The Lean theorem verifies the complete finite table independently and gives the fallback for every signed value outside the table. Replacing ILLEGAL's text failed the finite-table proof. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/go/token/token.go#L241-L250) · [Lean model](../../../../lean/GoLean/Go/Token/TokenIsKeyword.lean)

All 125,540 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The shared corpus exhausts signed 16-bit values, adds four native signed word edges, and uses 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The shared reviewer control passed 22 literal spelling and precedence cases. Rendering the left shift as a single less-than character failed one. The witnesses include symbolic constant names, operators, holes, and signed native extrema. [Comparison](../../../../difftest/go/token/token-is-keyword/check.go) · [Runnable control](../../../../difftest/go/token/token-is-keyword/review-spelling-precedence/main.go)

```sh
make diff TARGET=go/token PACKAGE=go/token SYMBOL=Token.String
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current exact replay passed 125,540 profiles and all 22 shared spelling and precedence controls. Changing the ILLEGAL spelling failed the finite-table proof. The native controls exercise holes, operator spelling, and formatting at the signed native limits.

Evidence SHA-256: `6c7ba3fa5414dbab02240d268bcdd2d5e9fa028a143446fd9f474aca10ab4313`
