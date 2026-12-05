# Independent review of `text/template/parse.CommandNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `1a60708cd3c526bd56b9875b6ab58b22616dfae5ddd23d881679def060d3398b`

Returns a typed-nil *CommandNode through Node for a nil receiver. Otherwise constructs a fresh canonical command with the original position and tree and appends the results of argument copies in order. A delegated panic propagates; no arguments leaves nil Args.

The independent native control rejected a mutant that shallow-copied the arguments. The shared fixture checks exact child-call order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,120 profiles per declaration: 120 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node, tree and argument interface identities to tags. Proves composition relative to the argument copy delegate. Fixture exercises nil interfaces, typed-nil pipes, real pipes, and hooked Copy results and failures. Allocation, capacities, nested copy semantics, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/CommandNode.lean) · [Comparison](../../../../../difftest/text/template/parse/command-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/command-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=CommandNode.Copy
```
