# Independent review of `text/template/parse.CommandNode.append`

**Verdict: FAITHFUL**

Evidence SHA-256: `c68d1ae42393e2f2f5e30abf85753984aae3ef17a2f73b8d56810c140be33a0a`

Appends the exact argument interface to the receiver Args, preserving earlier argument order and other metadata. A nil command receiver panics.

The independent native control rejected a mutant that collapsed a typed-nil interface. The shared fixture checks exact child-call order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,120 profiles per declaration: 120 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects argument and receiver identity, including nil and typed-nil interface values; observes native identity and slices by contents and nilness. Slice aliasing, capacity, allocation failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/CommandNode.lean) · [Comparison](../../../../../difftest/text/template/parse/command-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/command-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=CommandNode.append
```
