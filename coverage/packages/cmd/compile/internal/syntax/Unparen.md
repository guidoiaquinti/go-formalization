# Independent review of `cmd/compile/internal/syntax.Unparen`

**Verdict: FAITHFUL**

Evidence SHA-256: `b670cc9bc71b2f45290524d5bef2fe90dafca3928979b04fb067c51b00e68dcd`

The loop dereferences each successive parenthesis wrapper and returns the original first nonparenthesized interface. The control checks a nested wrapper ending in a typed-nil MapType and a wrapper ending in a typed-nil ParenExpr. Stopping after one layer disagreed with two of fifteen fixtures.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agreed on 4,896 fixed and 60,000 sampled expression shapes using seeds 17, 2718 and 65537. The model covers finite acyclic shapes, expression identity, representative typed-nil nodes and panic occurrence.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/expr-shape/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/expr-shape/review/main.go
```
