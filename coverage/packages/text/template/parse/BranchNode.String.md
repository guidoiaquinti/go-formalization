# Independent review of `text/template/parse.BranchNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `f7e3636520eef768c94309149b59e19ff00d0967d9a2a88f9d5341404c9916bc`

Renders the branch with a fresh empty builder, returning exact control delimiters and delegated child bytes on success and propagating any write panic.

The independent native control rejected a mutant that always rendered the if keyword. The shared fixture checks wrapper tags and exact returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,320 profiles per declaration: 320 fixed tag, nil, and delegate cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and delegates child rendering. The native check exercises nil, empty and writing child pointers, including partial delegated panic. Recursive child semantics, allocation failure, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/BranchNode.lean) · [Comparison](../../../../../difftest/text/template/parse/branch-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/branch-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=BranchNode.String
```
