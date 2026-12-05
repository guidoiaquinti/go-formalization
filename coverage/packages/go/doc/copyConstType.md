# Independent review of `go/doc.copyConstType`

**Verdict: FAITHFUL**

Evidence SHA-256: `155c1fcdc44364de3c0d5adb90fe70bf4425e66a92e53de196485e9b9eaf4034`

Rebuilds plain identifiers and selectors with identifier qualifiers, preserves names, sets the new identifier or qualifier position, and resets selector-member position and object links. Other expression shapes return nil, and nil pointers reached by the source cause panic.

The Go control checked identifier positions, cleared object links, and fresh nodes. It rejected a source mutation that reused the selected identifier. The integrated differential comparison passed on Go 1.27.0 darwin/arm64.

Same-package Go overlay and compiled Lean. 135 fixed branch combinations and 51,000 sampled profiles from PCG seeds (17,0), (103,0), and (2027,0), totaling 51,135 each.

Lean models output name bytes, positions, unsupported shapes and panic occurrence. The native check additionally checks fresh node identity across calls, cleared object pointers, and unchanged input identifiers. It samples constructed ASTs with identifier names and native token.Pos values.

[Model](../../../../lean/GoLean/Go/Doc/ASTHelpers.lean) · [Comparison](../../../../difftest/go/doc/ast-helpers/check.go) · [Native control](../../../../difftest/go/doc/ast-shapes-review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=copyConstType
```
