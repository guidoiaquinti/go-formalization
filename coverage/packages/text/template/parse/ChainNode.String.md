# Independent review of `text/template/parse.ChainNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `62a456fd55c3f693c8014730dd8f3b95ad17d082171319bb55155f469df335cb`

Renders with a fresh empty builder, returning exact raw bytes on success and propagating any write panic. A pipeline child is parenthesized and each field is prefixed by a period.

The independent native control rejected initializing the string builder with existing bytes. It also checked exact raw field bytes and wrapped pipeline output.

Same-package pinned Go overlay on darwin/arm64. 51,064 profiles per declaration: 64 fixed receiver/builder/child/panic combinations and 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and the projected child operation. Native cases exercise an ordinary child with simulated output and panic, a real pipeline delegating to that child, a nil interface, and a typed-nil pipeline. Recursion into other AST rendering methods, copied builders, concurrency, allocation failures, and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ChainRender.lean) · [Comparison](../../../../../difftest/text/template/parse/chain-render/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/chain-render/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ChainNode.String
```
