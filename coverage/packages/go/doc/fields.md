# Independent review of `go/doc.fields`

**Verdict: FAITHFUL**

Evidence SHA-256: `2e6f3b32afde8868df8b516abff7debeb8a75ab9a000e2e2f98c88b1b97b0845`

Returns a struct's field slice or an interface's method slice unchanged, flags only structs, and returns nil for other expression kinds. A typed nil struct or interface expression panics.

The Go control checked backing slice identity and nil versus nonnil empty slices. It rejected a source mutation that copied the slice. The integrated differential comparison passed on Go 1.27.0 darwin/arm64.

Same-package Go overlay and compiled Lean. 135 fixed branch combinations and 51,000 sampled profiles from PCG seeds (17,0), (103,0), and (2027,0), totaling 51,135 each.

Lean projects slice nilness, capacity and ordered field identities. The native check also compares backing addresses when the returned slice has storage. Other AST expression contents and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/ASTHelpers.lean) · [Comparison](../../../../difftest/go/doc/ast-helpers/check.go) · [Native control](../../../../difftest/go/doc/ast-shapes-review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=fields
```
