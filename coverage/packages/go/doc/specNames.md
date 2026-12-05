# Independent review of `go/doc.specNames`

**Verdict: FAITHFUL**

Evidence SHA-256: `c3ddcf4dafdbb465277a05f46334b7a28b7e068b410eb66d5122e83bc7f30423`

Returns identifier names in spec order and identifier order, preserving duplicates and raw string contents. A failed value-spec assertion, a typed-nil value spec or a nil identifier panics.

The theorem preserves ordered names and duplicates for any name type, with failure at a malformed spec or reached nil identifier. The independent Go control checked order, isolation, three nonnil empty results, and four malformed cases. The native control and Lean proof rejected taking just the first identifier from each spec.

Native Go 1.27.0 darwin/arm64 same-package overlay and compiled Lean agreed on 10 boundaries and 51,000 sampled profiles from PCG seed pairs (17,0), (103,0), and (2027,0). Names include empty strings, Unicode, NUL and a malformed UTF-8 byte.

Projects AST nodes to ordered name lists and invalid variants. The kernel theorem preserves all supplied name values for any name type and proves the panic outcome. It projects exact panic payloads, allocation and capacity away. The Go comparison checks that even an empty successful result is a nonnil slice.

[Model](../../../../lean/GoLean/Go/Doc/SpecNames.lean) · [Comparison](../../../../difftest/go/doc/spec-names/check.go) · [Reviewer control](../../../../difftest/go/doc/spec-names/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=specNames
```
