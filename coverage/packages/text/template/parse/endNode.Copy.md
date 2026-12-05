# Independent review of `text/template/parse.endNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `c81b60a968f65f2405810dc676cafa1bd58eb86ac6debddd6d5266f4ca5811ed`

A nil end receiver panics. Otherwise returns a fresh end node with canonical nodeEnd tag and unchanged position and tree pointer, including a nil tree.

The independent native control rejected a mutant that preserved a noncanonical input tag. The shared fixture checks exact bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,048 profiles per declaration: 48 fixed nil, delimiter, malformed bytes and integer boundaries plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node and tree identity to tags. The native check compares live pointers and changes the position on the copy. Allocation failure, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/EndNode.lean) · [Comparison](../../../../../difftest/text/template/parse/end-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/end-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=endNode.Copy
```
