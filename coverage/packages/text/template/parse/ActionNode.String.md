# Independent review of `text/template/parse.ActionNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `0dcc7e8e1ce3f27450dbefcf3e052953b46d3f299d8fd4d0be0f954e3cf64058`

Renders the action with a fresh empty builder, returning exact delimiter and delegated output bytes on success and propagating a write panic.

The native control rejected hard-coded default delimiters on a custom-delimiter node and checked exact byte segments.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,128 profiles per declaration: 128 fixed nil, delimiter, delegated failure and integer boundary cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models wrapper composition and projects pipeline writes. The native check exercises a real pipeline with a recording child writer that may write then panic. Recursive pipeline semantics, allocation identity, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ActionNode.lean) · [Comparison](../../../../../difftest/text/template/parse/action-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/action-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ActionNode.String
```
