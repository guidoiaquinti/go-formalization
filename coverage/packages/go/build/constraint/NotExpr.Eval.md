# Independent review of `go/build/constraint.NotExpr.Eval`

**Verdict: FAITHFUL**

The Go method calls the child with the original predicate and negates the normal result. Lean proves negation for either Boolean, panic propagation and failure when the receiver or child is absent. The native control also evaluates a nested disjunction with two observations of the same tag and a stateful predicate, and checks runtime panics from a nil receiver and absent child. A candidate omitting negation failed on a false child.

The existing comparison matched 51,040 cases per declaration on Go 1.27.0, Darwin/arm64, with 40 fixed profiles and 17,000 cases each for seeds 17, 2718 and 65537. Lean abstracts a panic to a single outcome. Go also checks the identity of the callback panic. The shared reviewer control replays 14 deterministic native profiles and rejects all four candidate mutants.

```sh
make diff TARGET=go/build/constraint PACKAGE=go/build/constraint SYMBOL=NotExpr.Eval
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/go/build/constraint/eval-review/main.go
```
Evidence SHA-256: `f10983ee906a5133da812ba47aa1fd47133780ea56c2d174307baa864ccc56d1`
