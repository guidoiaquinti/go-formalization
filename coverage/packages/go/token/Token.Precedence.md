# Independent review of `go/token.Token.Precedence`

**Verdict: FAITHFUL**

The pinned switch assigns the five binary-operator precedence levels and returns zero elsewhere. The Lean theorem characterizes every signed token against independently grouped operators. Changing logical OR's precedence from one to two failed the proof. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/go/token/token.go#L266-L280) · [Lean model](../../../../lean/GoLean/Go/Token/TokenIsKeyword.lean)

All 125,540 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The shared corpus exhausts signed 16-bit values, adds four native signed word edges, and uses 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The shared reviewer control passed 22 literal spelling and precedence cases. Flattening all nonzero precedences to one failed seven. Operators sharing their binary group's level and nonbinary operator-like tokens, including shift assignment, are distinguished in the full comparison. [Comparison](../../../../difftest/go/token/token-is-keyword/check.go) · [Runnable control](../../../../difftest/go/token/token-is-keyword/review-spelling-precedence/main.go)

```sh
make diff TARGET=go/token PACKAGE=go/token SYMBOL=Token.Precedence
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current exact replay passed 125,540 profiles and all 22 shared spelling and precedence controls. Assigning precedence two to logical OR failed the theorem that compares the switch with grouped operator membership.

Evidence SHA-256: `cfa72f28c3be844d812004a398d1039e994f4e97a25887f391394186e0a8a9ae`
