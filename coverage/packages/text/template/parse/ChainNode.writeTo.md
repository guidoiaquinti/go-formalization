# Independent review of `text/template/parse.ChainNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `7ff8b1cc52f9f38032137b26e692e2adaf8992631ec0688740a1425a4f16907d`

Appends the delegated child bytes, wrapping pipeline children in parentheses, then appends each field prefixed by a period. A delegate panic preserves earlier writes and skips the closing parenthesis and selectors. Nil receivers panic without writing; a pipeline with a nil builder panics before child rendering.

The independent native control rejected missing pipeline parentheses and deferred closing punctuation written after a child panic. It checked the partial buffer and nil builder or receiver branches.

Same-package pinned Go overlay on darwin/arm64. 51,064 profiles per declaration: 64 fixed receiver/builder/child/panic combinations and 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and the projected child operation. Native cases exercise an ordinary child with simulated output and panic, a real pipeline delegating to that child, a nil interface, and a typed-nil pipeline. Recursion into other AST rendering methods, copied builders, concurrency, allocation failures, and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ChainRender.lean) · [Comparison](../../../../../difftest/text/template/parse/chain-render/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/chain-render/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ChainNode.writeTo
```
