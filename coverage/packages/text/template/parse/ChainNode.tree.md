# Independent review of `text/template/parse.ChainNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `f4332cd527a3b8fdd2923af285b627ff06d490ee760636d8697c3f36359a81c1`

Returns the receiver’s exact tree pointer, including nil. A nil receiver panics.

The independent native control checked nil receivers and three nonnil fixtures. It rejected a mutant that cloned the returned tree instead of reusing its identity.

Same-package pinned Go comparison on darwin/arm64. 51,145 profiles per symbol: 145 fixed nil/metadata/identity/slice cases, plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Panic payload, concrete addresses, and concurrency are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ChainCopy.lean) · [Comparison](../../../../../difftest/text/template/parse/chain-copy/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/chain-copy/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ChainNode.tree
```
