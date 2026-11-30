# Independent review of `cmd/compile/internal/syntax.isTypeElem`

**Verdict: FAITHFUL**

Evidence SHA-256: `9df76441f2e54f331ec843b5fd3165e4b27539e3b2aa735b2cf2cb26e7115377`

The seven explicit type forms qualify, including the modeled typed-nil MapType. A parenthesis recurses. An operation checks the left child and then its nonnil right child before testing Tilde. Testing Tilde first ignored a typed-nil operation fault and disagreed with one of fifteen fixtures.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agreed on 4,896 fixed and 60,000 sampled expression shapes using seeds 17, 2718 and 65537. The model covers finite acyclic shapes, expression identity, representative typed-nil nodes and panic occurrence.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/expr-shape/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/expr-shape/review/main.go
```
