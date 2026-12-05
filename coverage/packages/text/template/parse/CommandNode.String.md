# Independent review of `text/template/parse.CommandNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `0e2b01b0cbcf0d96211c817a069ac7fd62d37b1288c9c1e9598f246f09f2180f`

Renders using a fresh empty builder with spaces between arguments and parentheses around pipes, propagating write failures.

The independent native control rejected a mutant that omitted pipeline parentheses. The shared fixture checks exact child-call order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,120 profiles per declaration: 120 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and delegated argument rendering. Native tests exercise ordinary and typed-nil pipes, nil/no-op args and delegated writes and panics. Nested rendering semantics, copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/CommandNode.lean) · [Comparison](../../../../../difftest/text/template/parse/command-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/command-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=CommandNode.String
```
