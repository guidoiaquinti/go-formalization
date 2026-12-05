# Independent review of `text/template/parse.BranchNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `533b17e2310957d207b438b3d19a9dc6d259d9c8ca9a84bf7f96a0b32e9c6fe4`

Appends the tag-specific opening action, delegated pipeline and body, an optional else action and delegated else body, and the end action. Uses the receiver tree delimiters. An unsupported tag or missing receiver/tree panics before writes. A child panic preserves earlier writes.

The independent native control rejected a mutant that wrote the end action after a later else-body panic. The shared fixture checks wrapper tags and exact returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,320 profiles per declaration: 320 fixed tag, nil, and delegate cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and delegated child rendering. Proves exact output for successful append-style delegates and partial output for a failing pipeline delegate. Other failure behavior is source-shaped and compared natively. Recursive child semantics, copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/BranchNode.lean) · [Comparison](../../../../../difftest/text/template/parse/branch-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/branch-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=BranchNode.writeTo
```
