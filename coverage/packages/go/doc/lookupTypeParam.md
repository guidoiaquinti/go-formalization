# Independent review of `go/doc.lookupTypeParam`

**Verdict: FAITHFUL**

Evidence SHA-256: `393409141c31f571b167ab6dd9596597958d1a7ddf023ebefb29ad35c404b071`

Returns the original identifier at the first exact byte-name match in field and name order, returns nil if there is no match, and panics if a nil field or identifier is reached first.

The independent native control checked ten traversal, pointer identity and panic cases. An actual pinned Go mutation that skipped a reached nil identifier failed.

Same-package pinned Go overlay and compiled Lean. Eight fixed cases and 51,000 sampled profiles from PCG seeds (17,0), (103,0), and (2027,0).

Projects field traversal to ordered raw names with identity tokens and nil entries. Panic payload, other AST metadata and concurrent mutation are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/TypeParam.lean) · [Comparison](../../../../difftest/go/doc/type-param/check.go) · [Reviewer control](../../../../difftest/go/doc/type-param/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=lookupTypeParam
```
